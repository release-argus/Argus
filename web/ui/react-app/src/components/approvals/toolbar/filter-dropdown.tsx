import { DndContext, type DragEndEvent } from '@dnd-kit/core';
import {
	arrayMove,
	SortableContext,
	verticalListSortingStrategy,
} from '@dnd-kit/sortable';
import { useQueryClient } from '@tanstack/react-query';
import { Eye } from 'lucide-react';
import { type FC, useCallback, useMemo } from 'react';
import RefreshVersionsMenuItem, {
	canRefreshDeployedVersion,
	canRefreshLatestVersion,
} from '@/components/approvals/toolbar/refresh-versions';
import { useToolbar } from '@/components/approvals/toolbar/toolbar-context';
import { Button } from '@/components/ui/button';
import { DropdownMenuCheckboxItemSortable } from '@/components/ui/dropdown-checkbox-sortable.tsx';
import {
	DropdownMenu,
	DropdownMenuCheckboxItem,
	DropdownMenuContent,
	DropdownMenuGroup,
	DropdownMenuItem,
	DropdownMenuLabel,
	DropdownMenuSeparator,
	DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import Tip from '@/components/ui/tip';
import {
	ACTIVE_HIDE_VALUES,
	APPROVALS_TOOLBAR_VIEW,
	approvalsToolbarViewOptions,
	HideValue,
	type HideValueType,
	TABLE_COLUMNS_HIDDEN_STORAGE_KEY,
	TABLE_COLUMNS_ORDER_STORAGE_KEY,
	toolbarHideOptions,
	toolbarTimestampOptions,
} from '@/constants/toolbar';
import { getServiceSummaries } from '@/hooks/use-services';
import { mergeColumnOrder } from '@/pages/approvals/layouts/table/column-order';
import {
	columnVisibilityForHidden,
	persistColumnVisibility,
	resetColumnVisibility,
} from '@/pages/approvals/layouts/table/column-visibility';
import { COLUMN_IDS } from '@/pages/approvals/layouts/table/columns.tsx';

type HideOptionKey = (typeof toolbarHideOptions)[number]['key'];

/**
 * FilterDropdown
 *
 * A dropdown component for toggling visibility filters on services.
 * It lists all `HIDE_OPTIONS`, allowing users to show or hide specific statuses,
 * and includes a reset option to restore the default visibility.
 */
const FilterDropdown: FC = () => {
	const queryClient = useQueryClient();
	const {
		values,
		cardTimestamps,
		defaultHide,
		toggleCardTimestamp,
		setHide,
		setView,
		tableInstance,
		tableColumnVisibility,
		setTableColumnVisibility,
		tableColumnOrder,
		tableDefaults,
		setTableColumnOrder,
		visibleServices,
	} = useToolbar();
	const currentHideValues = values.hide;
	const latestVersionRefreshable = useMemo(
		() => visibleServices.filter(canRefreshLatestVersion),
		[visibleServices],
	);
	const deployedVersionRefreshable = useMemo(
		() => visibleServices.filter(canRefreshDeployedVersion),
		[visibleServices],
	);

	const onDragEnd = (event: DragEndEvent) => {
		const { active, over } = event;
		// If it hasn't moved, exit.
		if (active.id === over?.id) return;

		// Swap the indexes.
		const oldIndex = tableColumnOrder.indexOf(String(active.id));
		const newIndex = over ? tableColumnOrder.indexOf(String(over.id)) : -1;

		const newOrder = arrayMove(tableColumnOrder, oldIndex, newIndex);

		setTableColumnOrder(newOrder);
		tableInstance?.setColumnOrder(newOrder);
	};

	// Sortable columns and visibility.
	const tableColumnOptions = tableInstance ? (
		<DndContext onDragEnd={onDragEnd}>
			<SortableContext
				items={tableColumnOrder}
				strategy={verticalListSortingStrategy}
			>
				{tableColumnOrder.map((colID) => {
					const col = tableInstance
						?.getAllColumns()
						.find((c) => c.id === colID);
					if (!col) return null;
					const meta = col.columnDef.meta;

					return (
						<DropdownMenuCheckboxItemSortable
							checked={
								tableColumnVisibility ? !!tableColumnVisibility[col.id] : true
							}
							id={col.id}
							key={col.id}
							label={meta?.label ?? col.id}
							onCheckedChange={(value) => col.toggleVisibility(!!value)}
						/>
					);
				})}
			</SortableContext>
		</DndContext>
	) : null;

	const handleHideOptionClick = useCallback(
		(key: HideOptionKey) => {
			const option = toolbarHideOptions.find((opt) => opt.key === key);
			if (!option) return;
			const { value: clickedValue } = option;

			const toggle = (val: number) => {
				const newValues = currentHideValues.includes(val as HideValueType)
					? currentHideValues.filter((v) => v !== val)
					: [...currentHideValues, val];
				setHide(newValues);
			};

			const flipActiveValues = () => {
				const newActiveHidden = ACTIVE_HIDE_VALUES.filter(
					(v) => !currentHideValues.includes(v),
				);
				const inactiveIsHidden = currentHideValues.includes(HideValue.Inactive);
				const newValues = inactiveIsHidden
					? [...newActiveHidden, HideValue.Inactive]
					: newActiveHidden;
				setHide(newValues);
			};

			if (ACTIVE_HIDE_VALUES.includes(clickedValue)) {
				const otherActiveValues = ACTIVE_HIDE_VALUES.filter(
					(v) => v !== clickedValue,
				);
				// If all other active statuses hidden, flip them all.
				if (otherActiveValues.every((v) => currentHideValues.includes(v))) {
					flipActiveValues();
					return;
				}
			}

			toggle(clickedValue);
		},
		[currentHideValues, setHide],
	);

	const handleResetHideFilters = useCallback(() => {
		setHide(defaultHide);
	}, [defaultHide, setHide]);

	// biome-ignore lint/correctness/useExhaustiveDependencies: queryClient stable.
	const handleResetColumns = useCallback(() => {
		const serviceSummaries = getServiceSummaries(queryClient);

		const visibility =
			tableDefaults?.hidden_columns === undefined
				? {}
				: columnVisibilityForHidden(tableDefaults.hidden_columns);
		if (tableDefaults?.hidden_columns === undefined) {
			resetColumnVisibility({ data: serviceSummaries, visibility });
			persistColumnVisibility(visibility);
		} else {
			localStorage.removeItem(TABLE_COLUMNS_HIDDEN_STORAGE_KEY);
		}
		setTableColumnVisibility(visibility);

		// Reset order.
		if (tableDefaults?.column_order === undefined) {
			setTableColumnOrder([...COLUMN_IDS]);
			localStorage.setItem(
				TABLE_COLUMNS_ORDER_STORAGE_KEY,
				COLUMN_IDS.join(','),
			);
		} else {
			setTableColumnOrder(mergeColumnOrder(tableDefaults.column_order));
			localStorage.removeItem(TABLE_COLUMNS_ORDER_STORAGE_KEY);
		}
	}, [tableDefaults]);

	const filterButtonTooltip = 'Filter shown services';

	return (
		<DropdownMenu>
			<DropdownMenuTrigger asChild>
				<div className="h-full cursor-pointer">
					<Tip
						content={filterButtonTooltip}
						delayDuration={500}
						touchDelayDuration={250}
					>
						<Button
							aria-label={filterButtonTooltip}
							className="rounded-e-none"
							size="icon-md"
							variant="outline"
						>
							<Eye />
						</Button>
					</Tip>
				</div>
			</DropdownMenuTrigger>
			<DropdownMenuContent className="w-max">
				<DropdownMenuGroup>
					<DropdownMenuLabel>Filters:</DropdownMenuLabel>
					{toolbarHideOptions.map(({ key, label, value }) => {
						const isSelected = currentHideValues.includes(value);
						return (
							<DropdownMenuCheckboxItem
								checked={isSelected}
								key={key}
								onClick={(event) => {
									event.preventDefault();
									handleHideOptionClick(key);
								}}
							>
								{label}
							</DropdownMenuCheckboxItem>
						);
					})}
					<DropdownMenuItem
						className="cursor-pointer"
						onClick={(event) => {
							event.preventDefault();
							handleResetHideFilters();
						}}
					>
						Reset filters
					</DropdownMenuItem>
				</DropdownMenuGroup>
				{values.view === APPROVALS_TOOLBAR_VIEW.GRID.value && (
					<>
						<DropdownMenuSeparator />
						<DropdownMenuGroup>
							<DropdownMenuLabel>Timestamps:</DropdownMenuLabel>
							{toolbarTimestampOptions.map(({ key, label }) => (
								<DropdownMenuCheckboxItem
									checked={cardTimestamps.includes(key)}
									key={key}
									onClick={(event) => {
										event.preventDefault();
										toggleCardTimestamp(key);
									}}
								>
									{label}
								</DropdownMenuCheckboxItem>
							))}
						</DropdownMenuGroup>
					</>
				)}
				<DropdownMenuSeparator className="sm:hidden" />
				<DropdownMenuGroup className="sm:hidden">
					<DropdownMenuLabel>Layout:</DropdownMenuLabel>
					{Object.values(approvalsToolbarViewOptions).map((option) => (
						<DropdownMenuCheckboxItem
							checked={
								option.value === APPROVALS_TOOLBAR_VIEW.GRID.value
									? values.view === APPROVALS_TOOLBAR_VIEW.GRID.value
									: values.view === APPROVALS_TOOLBAR_VIEW.TABLE.value
							}
							key={option.value}
							onClick={() => setView(option.value)}
						>
							{option.label}
						</DropdownMenuCheckboxItem>
					))}
				</DropdownMenuGroup>
				{(latestVersionRefreshable.length > 0 ||
					deployedVersionRefreshable.length > 0) && (
					<>
						<DropdownMenuSeparator />
						<DropdownMenuGroup>
							<DropdownMenuLabel>Refresh visible:</DropdownMenuLabel>
							{latestVersionRefreshable.length > 0 && (
								<RefreshVersionsMenuItem
									services={latestVersionRefreshable}
									target="latest_version"
								/>
							)}
							{deployedVersionRefreshable.length > 0 && (
								<RefreshVersionsMenuItem
									services={deployedVersionRefreshable}
									target="deployed_version"
								/>
							)}
						</DropdownMenuGroup>
					</>
				)}
				{tableInstance && (
					<>
						<DropdownMenuSeparator />
						<DropdownMenuGroup>
							<DropdownMenuLabel>Columns:</DropdownMenuLabel>
							{tableColumnOptions}
							<DropdownMenuItem
								className="cursor-pointer"
								onClick={(event) => {
									event.preventDefault();
									handleResetColumns();
								}}
							>
								Reset columns
							</DropdownMenuItem>
						</DropdownMenuGroup>
					</>
				)}
			</DropdownMenuContent>
		</DropdownMenu>
	);
};

export default FilterDropdown;
