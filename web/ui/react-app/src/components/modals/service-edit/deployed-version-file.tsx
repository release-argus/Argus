import { useEffect } from 'react';
import { useFormContext, useWatch } from 'react-hook-form';
import { FieldCheck, FieldText } from '@/components/generic/field';
import VersionWithRefresh from '@/components/modals/service-edit/version-with-refresh';
import { useSchemaContext } from '@/contexts/service-edit-zod-type';

/**
 * The `deployed_version` form fields for 'file' version.
 */
const DeployedVersionFile = () => {
	const name = 'deployed_version';
	const { typeDataDefaults } = useSchemaContext();
	const { getValues, trigger, setValue } = useFormContext();
	const defaults = typeDataDefaults?.deployed_version?.file;

	const regexTemplateFormName = `${name}.regex_template`;
	const templateToggleFormName = `${name}.template_toggle`;
	const templateToggle = (useWatch({
		name: templateToggleFormName,
	}) ?? false) as boolean;
	const regexTemplate = useWatch({ name: regexTemplateFormName }) as
		| string
		| undefined;
	// A default template always applies, so it cannot be toggled off.
	const hasDefaultTemplate = !!defaults?.regex_template;
	const regexRequired =
		templateToggle &&
		!defaults?.regex &&
		(!hasDefaultTemplate || !!regexTemplate);

	// biome-ignore lint/correctness/useExhaustiveDependencies: setValue stable
	useEffect(() => {
		if (hasDefaultTemplate) {
			if (!templateToggle) setValue(templateToggleFormName, true);
			return;
		}
		if (!templateToggle) {
			setValue(regexTemplateFormName, '');
			setValue(templateToggleFormName, false);
			void trigger(`${name}.regex`);
		}
	}, [hasDefaultTemplate, templateToggle]);

	// The toggle is shared with the url type, so drop a forced value on leaving 'file'.
	// biome-ignore lint/correctness/useExhaustiveDependencies: getValues/setValue stable
	useEffect(
		() => () => {
			if (hasDefaultTemplate && !getValues(regexTemplateFormName))
				setValue(templateToggleFormName, false);
		},
		[hasDefaultTemplate],
	);

	return (
		<>
			<FieldText
				colSize={{ lg: 9, sm: 8, xs: 8 }}
				label="Path"
				name={`${name}.path`}
				tooltip={{
					content:
						'Absolute path to a file allowed by settings.data.file_read_paths',
					type: 'string',
				}}
			/>
			<FieldText
				colSize={{ lg: templateToggle ? 6 : 11, sm: 11, xs: 10 }}
				defaultVal={defaults?.regex}
				label="RegEx"
				name={`${name}.regex`}
				required={regexRequired}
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
			<FieldCheck
				colSize={{ sm: 1, xs: 2 }}
				disabled={hasDefaultTemplate}
				label="T"
				name={templateToggleFormName}
				tooltip={{
					content: 'Use the RegEx with a template on the capture groups',
					type: 'string',
				}}
			/>
			{templateToggle && (
				<FieldText
					colSize={{ lg: 5, sm: 12 }}
					defaultVal={defaults?.regex_template}
					label="RegEx Template"
					name={regexTemplateFormName}
					tooltip={{
						content: String.raw`e.g. RegEx of 'v(\d)-(\d)-(\d)' on 'v4-0-1' with template '$1.$2.$3' would give '4.0.1'`,
						type: 'string',
					}}
				/>
			)}
			<VersionWithRefresh vType="deployed_version" />
		</>
	);
};

export default DeployedVersionFile;
