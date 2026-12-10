import { useIsMutating, useMutation } from '@tanstack/react-query';
import { ChevronRight, LoaderCircle } from 'lucide-react';
import type { FC, ReactNode } from 'react';
import { toast } from 'sonner';
import {
	DropdownMenuGroup,
	DropdownMenuItem,
	DropdownMenuLabel,
} from '@/components/ui/dropdown-menu';
import { cn } from '@/lib/utils';
import { beautifyGoErrors } from '@/utils';
import { mapRequest } from '@/utils/api/types/api-request-handler';
import { DEPLOYED_VERSION_LOOKUP_TYPE } from '@/utils/api/types/config/service/deployed-version';
import type { ServiceSummary } from '@/utils/api/types/config/summary';
import type { VersionTarget } from '@/utils/api/types/requests/service-refresh';
import { APIError } from '@/utils/errors';

const REFRESH_CONCURRENCY = 5;

const TARGET_LABEL: Record<VersionTarget, string> = {
	deployed_version: 'deployed versions',
	latest_version: 'latest versions',
};

// Per-target id updates in place; top-centre keeps it clear of update notifications
const toastOpts = (target: VersionTarget) =>
	({ id: `refresh-${target}`, position: 'top-center' }) as const;

// In display order.
const OUTCOMES = ['succeeded', 'failed', 'rateLimited'] as const;

type RefreshOutcome = (typeof OUTCOMES)[number];

const OUTCOME_LABEL: Record<RefreshOutcome, string> = {
	failed: 'Failed',
	rateLimited: 'Rate limited',
	succeeded: 'Succeeded',
};

type RefreshedService = { id: string; name: string };

type RefreshResults = Record<RefreshOutcome, RefreshedService[]>;

type RefreshOutcomeListProps = {
	id: string;
	label: string;
	onToggle: () => void;
	open: boolean;
	services: RefreshedService[];
};

/**
 * An outcome's count, which opens to list its services.
 */
const RefreshOutcomeList: FC<RefreshOutcomeListProps> = ({
	id,
	label,
	onToggle,
	open,
	services,
}) => {
	if (services.length === 0) return <span>{label}: 0</span>;

	return (
		<div>
			<button
				aria-controls={open ? id : undefined}
				aria-expanded={open}
				className="flex cursor-pointer items-center gap-1 hover:underline"
				onClick={onToggle}
				type="button"
			>
				<ChevronRight
					className={cn(
						'pointer-events-none size-3.5 transition-transform',
						open && 'rotate-90',
					)}
				/>
				{label}: {services.length}
			</button>
			{open && (
				// Stop Sonner reading a scroll as a swipe to dismiss.
				<ul
					className="text-muted-foreground max-h-40 touch-pan-y overflow-y-auto overscroll-contain pl-5"
					id={id}
					onPointerDown={(event) => event.stopPropagation()}
				>
					{services.map((svc) => (
						<li key={svc.id}>{svc.name}</li>
					))}
				</ul>
			)}
		</div>
	);
};

/**
 * Shows the results of a `target` refresh. Each outcome opens to list its
 * services.
 *
 * @param target - The version that was refreshed.
 * @param results - The services refreshed, by outcome.
 * @param open - The outcomes listed; undefined until one is toggled.
 */
const showRefreshResults = (
	target: VersionTarget,
	results: RefreshResults,
	open?: RefreshOutcome[],
) => {
	const toggle = (outcome: RefreshOutcome) =>
		showRefreshResults(
			target,
			results,
			open?.includes(outcome)
				? open.filter((o) => o !== outcome)
				: [...(open ?? []), outcome],
		);
	const show =
		results.failed.length > 0 || results.rateLimited.length > 0
			? toast.error
			: toast.success;

	// Sonner only re-measures a toast when its description changes, so each
	// toggle re-issues it. Once toggled, it stays 30s, like the config-error toast.
	show(`Refreshed ${TARGET_LABEL[target]}`, {
		...toastOpts(target),
		description: (
			<div className="flex flex-col gap-1">
				{OUTCOMES.filter((o) => o === 'succeeded' || results[o].length > 0).map(
					(o) => (
						<RefreshOutcomeList
							id={`refresh-${target}-${o}`}
							key={o}
							label={OUTCOME_LABEL[o]}
							onToggle={() => toggle(o)}
							open={open?.includes(o) ?? false}
							services={results[o]}
						/>
					),
				)}
			</div>
		),
		duration: open ? 30_000 : undefined,
	});
};

/**
 * Whether a service's latest_version can be re-queried.
 *
 * @param svc - The service summary to check.
 * @returns True if the service is active and its latest_version type is known.
 */
export const canRefreshLatestVersion = (svc: ServiceSummary): boolean =>
	svc.active !== false && Boolean(svc.type);

/**
 * Whether a service's deployed_version has an external source to re-query.
 *
 * @param svc - The service summary to check.
 * @returns True if the service is active and its deployed_version can be re-queried.
 */
export const canRefreshDeployedVersion = (svc: ServiceSummary): boolean =>
	svc.active !== false &&
	Boolean(svc.deployed_version_type) &&
	svc.deployed_version_type !== DEPLOYED_VERSION_LOOKUP_TYPE.MANUAL.value;

/**
 * Re-queries the `target` version of each of `services`.
 *
 * @param target - The version to re-query.
 * @param services - The services to re-query.
 * @returns `refresh` to start a run, and whether one is running.
 */
const useRefreshVersions = (
	target: VersionTarget,
	services: ServiceSummary[],
) => {
	const label = TARGET_LABEL[target];
	const total = services.length;
	const mutationKey = ['refresh-versions', target];
	const isRunning = useIsMutating({ mutationKey }) > 0;

	const { mutate: refreshVisible } = useMutation({
		mutationFn: async () => {
			let completed = 0;
			const results: RefreshResults = {
				failed: [],
				rateLimited: [],
				succeeded: [],
			};
			// Display names of the services being refreshed, by ID.
			const inFlight = new Map<string, string>();

			const showProgress = () => {
				toast.loading(`Refreshing ${label}: ${completed}/${total}`, {
					...toastOpts(target),
					description:
						inFlight.size > 0 ? (
							<ul className="text-muted-foreground">
								{[...inFlight].map(([id, name]) => (
									<li key={id}>{name}…</li>
								))}
							</ul>
						) : undefined,
				});
			};
			showProgress();

			let next = 0;
			const worker = async () => {
				while (next < services.length) {
					const svc = services[next++];
					const refreshed = { id: svc.id, name: svc.name ?? svc.id };
					inFlight.set(svc.id, refreshed.name);
					showProgress();
					try {
						await mapRequest('VERSION_REFRESH', {
							dataSemanticVersioning: null,
							dataTarget: target,
							original: null,
							originalSemanticVersioning: null,
							serviceID: svc.id,
						});
						results.succeeded.push(refreshed);
					} catch (error) {
						if (error instanceof APIError && error.status === 429) {
							results.rateLimited.push(refreshed);
						} else {
							results.failed.push(refreshed);
						}
					} finally {
						inFlight.delete(svc.id);
						completed += 1;
						showProgress();
					}
				}
			};
			await Promise.all(
				Array.from(
					{ length: Math.min(REFRESH_CONCURRENCY, services.length) },
					worker,
				),
			);

			return results;
		},
		mutationKey,
		onError: (error) => {
			toast.error(`Failed to refresh ${label}`, {
				...toastOpts(target),
				description: beautifyGoErrors(error.message),
			});
		},
		onSuccess: (results) => showRefreshResults(target, results),
	});

	return { isRunning, refresh: () => refreshVisible() };
};

type RefreshMenuItemProps = {
	children: ReactNode;
	disabled: boolean;
	name: string;
	onClick: () => void;
};

const RefreshMenuItem: FC<RefreshMenuItemProps> = ({
	children,
	disabled,
	name,
	onClick,
}) => (
	<DropdownMenuItem
		aria-label={name}
		className="cursor-pointer"
		disabled={disabled}
		inset
		onClick={onClick}
	>
		{children}
		{disabled && <LoaderCircle className="ml-2 animate-spin" />}
	</DropdownMenuItem>
);

type RefreshVisibleMenuGroupProps = {
	deployed: ServiceSummary[];
	latest: ServiceSummary[];
};

/**
 * The filter dropdown's refresh actions for the visible services.
 */
const RefreshVisibleMenuGroup: FC<RefreshVisibleMenuGroupProps> = ({
	deployed,
	latest,
}) => {
	const latestRefresh = useRefreshVersions('latest_version', latest);
	const deployedRefresh = useRefreshVersions('deployed_version', deployed);

	return (
		<DropdownMenuGroup>
			<DropdownMenuLabel>Refresh visible:</DropdownMenuLabel>
			{latest.length > 0 && (
				<RefreshMenuItem
					disabled={latestRefresh.isRunning}
					name="Refresh visible latest versions"
					onClick={latestRefresh.refresh}
				>
					Latest versions
				</RefreshMenuItem>
			)}
			{deployed.length > 0 && (
				<RefreshMenuItem
					disabled={deployedRefresh.isRunning}
					name="Refresh visible deployed versions"
					onClick={deployedRefresh.refresh}
				>
					Deployed versions
				</RefreshMenuItem>
			)}
		</DropdownMenuGroup>
	);
};

export default RefreshVisibleMenuGroup;
