import { useIsMutating, useMutation } from '@tanstack/react-query';
import { LoaderCircle } from 'lucide-react';
import type { FC } from 'react';
import { toast } from 'sonner';
import { DropdownMenuItem } from '@/components/ui/dropdown-menu';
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

type RefreshVersionsMenuItemProps = {
	services: ServiceSummary[];
	target: VersionTarget;
};

/**
 * Re-queries the `target` version of each of `services`.
 */
const RefreshVersionsMenuItem: FC<RefreshVersionsMenuItemProps> = ({
	services,
	target,
}) => {
	const label = TARGET_LABEL[target];
	const total = services.length;
	const mutationKey = ['refresh-versions', target];
	const isRunning = useIsMutating({ mutationKey }) > 0;

	const { mutate: refreshVisible } = useMutation({
		mutationFn: async () => {
			let completed = 0;
			let failed = 0;
			let rateLimited = 0;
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
					inFlight.set(svc.id, svc.name ?? svc.id);
					showProgress();
					try {
						await mapRequest('VERSION_REFRESH', {
							dataSemanticVersioning: null,
							dataTarget: target,
							original: null,
							originalSemanticVersioning: null,
							serviceID: svc.id,
						});
					} catch (error) {
						if (error instanceof APIError && error.status === 429) {
							rateLimited += 1;
						} else {
							failed += 1;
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

			return { failed, rateLimited, total };
		},
		mutationKey,
		onError: (error) => {
			toast.error(`Failed to refresh ${label}`, {
				...toastOpts(target),
				description: beautifyGoErrors(error.message),
			});
		},
		onSuccess: ({ failed, rateLimited, total }) => {
			if (failed > 0 || rateLimited > 0) {
				toast.error(`Refreshed ${label}`, {
					description: (
						<div className="flex flex-col gap-1">
							<span>Succeeded: {total - failed - rateLimited}</span>
							{failed > 0 && <span>Failed: {failed}</span>}
							{rateLimited > 0 && <span>Rate limited: {rateLimited}</span>}
						</div>
					),
					...toastOpts(target),
				});
			} else {
				toast.success(`Refreshed ${label}`, {
					description: `Succeeded: ${total}`,
					...toastOpts(target),
				});
			}
		},
	});

	return (
		<DropdownMenuItem
			className="cursor-pointer"
			disabled={isRunning}
			onClick={() => refreshVisible()}
		>
			Refresh visible {label}
			{isRunning && <LoaderCircle className="ml-2 animate-spin" />}
		</DropdownMenuItem>
	);
};

export default RefreshVersionsMenuItem;
