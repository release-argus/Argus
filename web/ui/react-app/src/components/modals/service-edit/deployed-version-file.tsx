import { useEffect } from 'react';
import { useFormContext, useWatch } from 'react-hook-form';
import { FieldCheck, FieldText } from '@/components/generic/field';
import VersionWithRefresh from '@/components/modals/service-edit/version-with-refresh';

/**
 * The `deployed_version` form fields for 'file' version.
 */
const DeployedVersionFile = () => {
	const name = 'deployed_version';
	const { trigger, setValue } = useFormContext();

	const regexTemplateFormName = `${name}.regex_template`;
	const templateToggleFormName = `${name}.template_toggle`;
	const templateToggle = (useWatch({
		name: templateToggleFormName,
	}) ?? false) as boolean;

	// biome-ignore lint/correctness/useExhaustiveDependencies: setValue stable
	useEffect(() => {
		if (!templateToggle) {
			setValue(regexTemplateFormName, '');
			setValue(templateToggleFormName, false);
			void trigger(`${name}.regex`);
		}
	}, [templateToggle]);

	return (
		<>
			<FieldText
				colSize={{ lg: 9, sm: 8, xs: 8 }}
				label="Path"
				name={`${name}.path`}
				tooltip={{
					content:
						'Absolute path to a file allowed by configured settings.data.file_read_paths',
					type: 'string',
				}}
			/>
			<FieldText
				colSize={{ lg: templateToggle ? 6 : 11, sm: 5, xs: 4 }}
				label="RegEx"
				name={`${name}.regex`}
				required={templateToggle ? 'Required for template' : undefined}
				tooltip={{
					ariaLabel:
						'RegEx to extract the version from the file, e.g. v([0-9.]+)',
					content: (
						<>
							RegEx to extract the version from the file, e.g.{' '}
							<span className="bold underline">v([0-9.]+)</span>
						</>
					),
					type: 'element',
				}}
			/>
			{templateToggle && (
				<FieldText
					className="order-2 lg:order-1"
					colSize={{ lg: 5, sm: 12 }}
					label="RegEx Template"
					name={regexTemplateFormName}
					tooltip={{
						content: String.raw`e.g. RegEx of 'v(\d)-(\d)-(\d)' on 'v4-0-1' with template '$1.$2.$3' would give '4.0.1'`,
						type: 'string',
					}}
				/>
			)}
			<FieldCheck
				className="order-1 lg:order-2"
				colSize={{ sm: 1, xs: 2 }}
				label="T"
				name={templateToggleFormName}
				tooltip={{
					content: 'Use the RegEx with a template on the capture groups',
					type: 'string',
				}}
			/>
			<VersionWithRefresh className="order-3" vType="deployed_version" />
		</>
	);
};

export default DeployedVersionFile;
