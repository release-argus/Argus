import { type FC, useMemo } from 'react';
import { useFormContext } from 'react-hook-form';
import { FieldSelect } from '@/components/generic/field';
import DeployedVersionFile from '@/components/modals/service-edit/deployed-version-file';
import DeployedVersionManual from '@/components/modals/service-edit/deployed-version-manual';
import DeployedVersionURL from '@/components/modals/service-edit/deployed-version-url';
import { withDefaultOption } from '@/components/modals/service-edit/util';
import {
	AccordionContent,
	AccordionItem,
	AccordionTrigger,
} from '@/components/ui/accordion';
import { useSchemaContext } from '@/contexts/service-edit-zod-type';
import { useServiceSummary } from '@/hooks/use-service-summary';
import { useWatchWithDefault } from '@/hooks/use-watch-with-default';
import {
	DEPLOYED_VERSION_LOOKUP_TYPE,
	type DeployedVersionLookupType,
	deployedVersionLookupTypeOptions,
} from '@/utils/api/types/config/service/deployed-version';
import {
	type NullString,
	resolveNullString,
} from '@/utils/api/types/config-edit/shared/null-string';

const RENDER_TYPE_COMPONENTS: Record<DeployedVersionLookupType, FC> = {
	file: DeployedVersionFile,
	manual: DeployedVersionManual,
	url: DeployedVersionURL,
};

/**
 * The `deployed_version` form fields.
 */
const EditServiceDeployedVersion = () => {
	const name = 'deployed_version';
	const { serviceID, schemaDataDefaults } = useSchemaContext();
	const defaultType = schemaDataDefaults?.deployed_version?.type;
	const { clearErrors, setValue } = useFormContext();

	const selectedType = useWatchWithDefault<DeployedVersionLookupType>(
		`${name}.type`,
		defaultType,
	);
	const TypeComponent =
		(selectedType && RENDER_TYPE_COMPONENTS[selectedType]) ??
		DeployedVersionURL;
	const { data: serviceData } = useServiceSummary(serviceID);

	// URL type: fill the row with type+method.
	const typeColSize =
		selectedType === DEPLOYED_VERSION_LOOKUP_TYPE.URL.value ? 6 : 4;

	// Add default to type options.
	const typeOptions = useMemo(
		() => withDefaultOption(deployedVersionLookupTypeOptions, defaultType),
		[defaultType],
	);

	return (
		<AccordionItem value="deployed_version">
			<AccordionTrigger>Deployed Version:</AccordionTrigger>
			<AccordionContent className="grid grid-cols-12 gap-2">
				<FieldSelect
					colSize={{ lg: 3, sm: typeColSize, xs: typeColSize }}
					label="Type"
					name={`${name}.type`}
					onChange={(opt) => {
						const serviceStatus = serviceData?.status;
						const newType = resolveNullString(
							opt?.value as DeployedVersionLookupType | NullString,
							defaultType,
						);
						if (newType === DEPLOYED_VERSION_LOOKUP_TYPE.MANUAL.value) {
							setValue(
								`${name}.version`,
								serviceStatus?.deployed_version ??
									serviceStatus?.latest_version ??
									'',
							);
						}
						// Errors on the previous type's fields no longer apply.
						if (newType !== selectedType) clearErrors(name);
						return opt;
					}}
					options={typeOptions}
				/>
				<TypeComponent />
			</AccordionContent>
		</AccordionItem>
	);
};

export default EditServiceDeployedVersion;
