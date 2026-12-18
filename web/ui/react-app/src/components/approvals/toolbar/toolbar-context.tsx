import type { ColumnVisibilityState, Table } from '@tanstack/react-table';
import {
	createContext,
	type Dispatch,
	type SetStateAction,
	useContext,
} from 'react';
import type { DataTableFeatures } from '@/components/ui/data-table';
import type {
	ApprovalsToolbarOptions,
	CardTimestampType,
	HideValueType,
	ToolbarViewOption,
} from '@/constants/toolbar';
import type { TableDefaults } from '@/pages/approvals/layouts/table/column-order';
import type { TagsTriType } from '@/types/util';
import type { ServiceSummary } from '@/utils/api/types/config/summary';

export type ToolbarContextValue = {
	/* Current values reflected from URL/search params */
	values: ApprovalsToolbarOptions;

	/* Sets the 'search' value in the URL */
	setSearch: (value: string) => void;
	/* Sets the 'tags' value in the URL */
	setTags: (value: TagsTriType) => void;
	/* Sets the 'hide' value in the URL */
	setHide: (value: number[]) => void;
	/* The 'hide' filters to fall back to, saved by the user or built in */
	defaultHide: HideValueType[];
	/* Sets the 'view' value in the URL */
	setView: (value: ToolbarViewOption) => void;
	/* Toggles the 'editMode' value in the URL */
	toggleEditMode: () => void;

	/* Timestamps shown at the bottom of the service card */
	cardTimestamps: CardTimestampType[];
	/* Toggles a timestamp shown at the bottom of the service card */
	toggleCardTimestamp: (value: CardTimestampType) => void;

	/* Tanstack table instance */
	tableInstance?: Table<DataTableFeatures, ServiceSummary>;
	/* Function to set the table instance */
	setTableInstance: (
		value: Table<DataTableFeatures, ServiceSummary> | undefined,
	) => void;
	/* Order of columns in the table */
	tableColumnOrder: string[];
	/* Installation-wide defaults, once loaded for table view. */
	tableDefaults?: TableDefaults;
	/* Sets the order of columns in the table */
	setTableColumnOrder: Dispatch<SetStateAction<string[]>>;
	/* Visible columns in the table */
	tableColumnVisibility: ColumnVisibilityState;
	/* Sets the visibility of a column in the table */
	setTableColumnVisibility: Dispatch<SetStateAction<ColumnVisibilityState>>;

	/* Saves the current order of the service list */
	onSaveOrder: () => Promise<void>;
	/* Whether the order of the service list has changed */
	hasOrderChanged: boolean;

	/* Services currently visible under the toolbar filters, in dashboard order.
	   Includes still-loading placeholders. */
	visibleServices: ServiceSummary[];
};

const ToolbarContext = createContext<ToolbarContextValue | null>(null);

export const ToolbarProvider = ToolbarContext.Provider;

export const useToolbar = (): ToolbarContextValue => {
	const context = useContext(ToolbarContext);
	if (!context) {
		throw new Error('useToolbar must be used within a ToolbarProvider');
	}
	return context;
};
