import { useMutation, useQueryClient } from '@tanstack/react-query';
import { LoaderCircle, Save } from 'lucide-react';
import { useState } from 'react';
import { Controller, useFormContext, useWatch } from 'react-hook-form';
import { FieldLabel } from '@/components/generic/field';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Field, FieldGroup } from '@/components/ui/field';
import {
	InputGroup,
	InputGroupAddon,
	InputGroupButton,
	InputGroupInput,
} from '@/components/ui/input-group';
import { useSchemaContext } from '@/contexts/service-edit-zod-type';
import { useServiceSummary } from '@/hooks/use-service-summary';
import useValuesRefetch from '@/hooks/values-refetch';
import { cn } from '@/lib/utils';
import { beautifyGoErrors } from '@/utils';
import { mapRequest } from '@/utils/api/types/api-request-handler';
import { DEPLOYED_VERSION_LOOKUP_TYPE } from '@/utils/api/types/config/service/deployed-version';
import { resolveNullString } from '@/utils/api/types/config-edit/shared/null-string';
import { applyDeployedVersionUpdate } from '@/utils/api/types/requests/service-edit';

/* The throttle time for saving the version. */
const SAVE_THROTTLE_MS = 1000;

/**
 * The `deployed_version` form fields for 'manual' version.
 */
const DeployedVersionManual = () => {
	const name = 'deployed_version.version';
	const { serviceID, schemaData, schemaDataDefaults } = useSchemaContext();
	const queryClient = useQueryClient();
	const { control } = useFormContext();
	const { data: serviceData } = useServiceSummary(serviceID);

	const [lastFetched, setLastFetched] = useState(0);

	const versionField = useWatch({ name: name }) as string;
	const { data: semanticVersioning, refetchData: refetchSemanticVersioning } =
		useValuesRefetch<boolean>('options.semantic_versioning');

	const original = schemaData?.deployed_version;
	const originalIsManual =
		resolveNullString(
			original?.type,
			schemaDataDefaults?.deployed_version?.type,
		) === DEPLOYED_VERSION_LOOKUP_TYPE.MANUAL.value;
	const originalOptions = schemaData?.options;

	const canSave =
		serviceID &&
		originalIsManual &&
		versionField !== serviceData?.status?.deployed_version;

	const handleSave = async () => {
		if (!serviceID) return;
		// Prevent refetching too often.
		const currentTime = Date.now();
		if (currentTime - lastFetched < SAVE_THROTTLE_MS || !versionField) return;

		refetchSemanticVersioning();

		// setTimeout to allow time for the refetch states above.
		await new Promise((resolve) => setTimeout(resolve, 0));

		setLastFetched(currentTime);
		try {
			const data = await saveVersion();
			applyDeployedVersionUpdate(queryClient, serviceID, data.version || '');
		} catch (_) {
			// Ignore.
		} finally {
			document.getElementById('version')?.focus();
		}
	};

	const {
		mutateAsync: saveVersion,
		error: mutationError,
		isPending: isSaving,
	} = useMutation({
		mutationFn: () =>
			mapRequest('VERSION_REFRESH', {
				data: {
					type: DEPLOYED_VERSION_LOOKUP_TYPE.MANUAL.value,
					version: versionField,
				},
				dataSemanticVersioning: semanticVersioning ?? null,
				dataTarget: 'deployed_version',
				original: originalIsManual
					? // Use live deployed version.
						{
							type: DEPLOYED_VERSION_LOOKUP_TYPE.MANUAL.value,
							version: serviceData?.status?.deployed_version ?? '',
						}
					: original,
				originalSemanticVersioning:
					originalOptions?.semantic_versioning ?? null,
				serviceID: serviceID,
			}),
	});

	return (
		<>
			<FieldGroup className="col-span-8 py-1 lg:col-span-9">
				<Controller
					control={control}
					defaultValue={serviceData?.status?.deployed_version ?? ''}
					name={name}
					render={({ field, fieldState }) => (
						<Field data-invalid={fieldState.invalid}>
							<FieldLabel
								htmlFor={name}
								text="Version"
								tooltip={{
									content: 'The version that you have deployed',
									type: 'string',
								}}
							/>
							<InputGroup>
								<InputGroupInput
									{...field}
									className={cn(
										mutationError &&
											'border-destructive focus:ring-destructive',
									)}
									id="version"
									type="text"
								/>
								{canSave && field.value && (
									<InputGroupAddon align="inline-end" className="py-0! pr-1.5!">
										<InputGroupButton
											aria-label="Save version"
											className="rounded-l-none border-l"
											disabled={isSaving || !field.value}
											onClick={handleSave}
											size="icon-md"
											variant="outline"
										>
											{isSaving ? (
												<LoaderCircle className="h-full animate-spin" />
											) : (
												<Save />
											)}
										</InputGroupButton>
									</InputGroupAddon>
								)}
							</InputGroup>
						</Field>
					)}
				/>
			</FieldGroup>
			{mutationError && (
				<span className="col-span-full mb-2 w-full pt-1 break-all">
					<Alert variant="destructive">
						<AlertTitle>Failed to save version:</AlertTitle>
						<AlertDescription>
							{beautifyGoErrors(mutationError.message)}
						</AlertDescription>
					</Alert>
				</span>
			)}
		</>
	);
};

export default DeployedVersionManual;
