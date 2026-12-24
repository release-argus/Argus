'use client';

import {
	closestCenter,
	DndContext,
	type DragEndEvent,
	type SensorOptions,
} from '@dnd-kit/core';
import type { SensorDescriptor } from '@dnd-kit/core/dist/sensors/types';
import { SortableContext, useSortable } from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import {
	type Cell,
	type ColumnDef,
	type ColumnVisibilityState,
	columnOrderingFeature,
	columnVisibilityFeature,
	createSortedRowModel,
	FlexRender,
	metaHelper,
	type Row,
	type RowData,
	rowSortingFeature,
	type SortingState,
	sortFn_alphanumeric,
	sortFn_text,
	type Table as TableInstance,
	tableFeatures,
	useTable,
} from '@tanstack/react-table';
import { GripVertical } from 'lucide-react';
import {
	type CSSProperties,
	type Dispatch,
	type Ref,
	type SetStateAction,
	useEffect,
	useRef,
	useState,
} from 'react';
import { Button } from '@/components/ui/button';
import {
	Table,
	TableBody,
	TableCell,
	TableHead,
	TableHeader,
	TableRow,
} from '@/components/ui/table';
import { cn } from '@/lib/utils';

export type ExtraColumnMeta = {
	/* Hide the column when all values are empty. */
	hideWhenAllValuesEmpty?: boolean;
	/* Hidden column state. */
	hidden?: boolean;
	/* Column label. */
	label?: string;
};

type ExtraTableMeta = {
	/* Resets the table sorting. */
	resetSorting?: () => void;
};

/* The table features, row models and sort functions this table registers. */
export const dataTableFeatures = tableFeatures({
	columnMeta: metaHelper<ExtraColumnMeta>(),
	columnOrderingFeature,
	columnVisibilityFeature,
	rowSortingFeature,
	sortedRowModel: createSortedRowModel(),
	sortFns: { alphanumeric: sortFn_alphanumeric, text: sortFn_text },
	tableMeta: metaHelper<ExtraTableMeta>(),
});

export type DataTableFeatures = typeof dataTableFeatures;

type SortableRowProps<TData extends RowData> = {
	/* Visible cells, in column order. */
	cells: Cell<DataTableFeatures, TData>[];
	/* React Table row. */
	row: Row<DataTableFeatures, TData>;
	/* Function to get extra row CSS class names. */
	getRowClassName?: (row: Row<DataTableFeatures, TData>) => string | undefined;
};

/**
 * A drag-and-drop sortable table row.
 *
 * @param cells - Visible cells, in column order.
 * @param row - React Table row.
 * @param enabled - Whether drag-and-drop sorting is enabled.
 * @param getRowClassName - Function to get extra row CSS class names.
 */
const SortableRow = <TData extends RowData>({
	cells,
	row,
	getRowClassName,
}: SortableRowProps<TData>) => {
	const id = row.id;
	const {
		attributes,
		listeners,
		setNodeRef,
		transform,
		transition,
		isDragging,
	} = useSortable({
		id: id,
	});

	const style: CSSProperties = {
		transform: CSS.Transform.toString(transform),
		transition,
	};

	return (
		<TableRow
			className={cn(
				'odd:bg-muted/30',
				isDragging && 'bg-secondary! z-100',
				getRowClassName?.(row),
			)}
			data-service-id={id}
			ref={setNodeRef as Ref<HTMLTableRowElement>}
			style={style}
		>
			<TableCell className="h-full w-8 py-0 align-middle">
				<Button
					{...listeners}
					{...attributes}
					aria-label="Drag handle"
					className="text-muted-foreground cursor-grab touch-none px-0! py-2"
					size="sm"
					variant="ghost"
				>
					<GripVertical />
				</Button>
			</TableCell>
			{cells.map((cell) => (
				<TableCell key={cell.id}>
					<FlexRender cell={cell} />
				</TableCell>
			))}
		</TableRow>
	);
};

/* Drag and drop properties. */
type DataTableDndProps = {
	dnd:
		| {
				/* Flag to indicate whether drag-and-drop sorting is enabled. */
				enabled: false;
		  }
		| {
				/* Flag to indicate whether drag-and-drop sorting is enabled. */
				enabled: true;
				/* The current order of rows. */
				order: string[];
				/* An array of sensor descriptors for drag-and-drop operations. */
				sensors: SensorDescriptor<SensorOptions>[];
				/* A function invoked after the drag-and-drop interaction on services is completed. */
				onDragEnd: (event: DragEndEvent) => void;
		  };
};

/* Sorting properties that can optionally push sorting upwards. */
type DataTableSortPushProps = {
	sortToOrder:
		| {
				/* Flag to indicate whether sorting is enabled */
				enabled: false;
		  }
		| {
				/* Flag to indicate whether sorting is enabled */
				enabled: true;
		  }
		| {
				/* Flag to indicate whether sorting is enabled */
				enabled: true;
				/* Function to run when the row order changes. */
				onOrderChange: (ids: string[]) => void;
		  };
};

/* Sorting reset properties. */
type DataTableResetProps = {
	/* Resets the table sorting. */
	resetSorting?: () => void;
	/* When this numeric signal changes, the table sorting will be reset. */
	resetSortingSignal?: number;
};

/* Column order properties. */
type DataTableColumnOrderProps = {
	/* Order of columns */
	columnOrder: string[];
	/* Sets the visibility of a column */
	setColumnOrder: Dispatch<SetStateAction<string[]>>;
};

/* Column visibility properties. */
type DataTableColumnVisibilityProps = {
	/* Visible columns */
	columnVisibility: ColumnVisibilityState;
	/* Sets the visibility of a column */
	setColumnVisibility: Dispatch<SetStateAction<ColumnVisibilityState>>;
};

type DataTableProps<TData extends RowData> = {
	/* React Table columns. */
	columns: ColumnDef<DataTableFeatures, TData>[];
	/* React Table data. */
	data: TData[];
	/* Function to get extra row CSS class names. */
	getRowClassName?: (row: Row<DataTableFeatures, TData>) => string | undefined;
	/* Function to get the unique ID of a row. */
	getRowID: (row: TData) => string;
	/* Message to display when there is no data. */
	noDataMessage?: string;
	/* Callback invoked when the table is ready. */
	onTableReady?: (table: TableInstance<DataTableFeatures, TData>) => void;
} & DataTableDndProps &
	DataTableSortPushProps &
	DataTableResetProps &
	DataTableColumnOrderProps &
	DataTableColumnVisibilityProps;

/**
 * A table component that supports optional row drag-and-drop, column sorting, and column reordering.
 *
 * @param columns - React Table columns.
 * @param data - React Table data.
 * @param dnd - Drag and drop properties.
 * @param sortToOrder - Sorting properties that can optionally push sorting upwards.
 * @param resetSortingSignal - When this numeric signal changes, the table sorting will be reset.
 * @param resetSorting - Resets the table sorting.
 * @param getRowClassName - Function to get extra row CSS class names.
 * @param getRowID - Function to get the unique ID of a row.
 * @param noDataMessage - Message to display when there is no data.
 * @param onTableReady - Callback invoked when the table is ready.
 * @param columnOrder - Order of columns.
 * @param setColumnOrder - Sets the visibility of a column.
 * @param columnVisibility - Visible columns.
 * @param setColumnVisibility - Sets the visibility of a column.
 */
export const DataTable = <TData extends RowData>({
	columns,
	data,
	dnd = { enabled: false },
	sortToOrder = { enabled: false },
	resetSortingSignal,
	resetSorting,
	getRowClassName,
	getRowID,
	noDataMessage,
	onTableReady,
	columnOrder,
	setColumnOrder,
	columnVisibility,
	setColumnVisibility,
}: DataTableProps<TData>) => {
	const [sorting, setSorting] = useState<SortingState>([]);

	const orderRef = useRef<{
		/**
		 * The serialised string of row IDs from the last time `sortToOrder.onOrderChange` was called.
		 * Used to avoid emitting duplicate orders when rows or sorting haven't changed.
		 * */
		lastEmittedOrder: string | null;
		/**
		 * When a reset is requested (e.g. edit mode toggled off),
		 * suppress the push of the current sorted row order upwards.
		 */
		skipNextPush: boolean;
	}>({
		lastEmittedOrder: null,
		skipNextPush: false,
	});

	const table = useTable({
		columns: columns,
		data: data,
		enableSorting: sortToOrder.enabled,
		features: dataTableFeatures,
		getRowId: getRowID,
		meta: { resetSorting: resetSorting },
		onColumnOrderChange: setColumnOrder,
		onColumnVisibilityChange: setColumnVisibility,
		onSortingChange: setSorting,
		state: {
			columnOrder,
			columnVisibility,
			sorting,
		},
	});
	// biome-ignore lint/correctness/useExhaustiveDependencies: table stable.
	useEffect(() => {
		if (onTableReady) onTableReady(table);
	}, [onTableReady]);

	// Reset sorting when asked by parent (e.g. when order reset is triggered).
	useEffect(() => {
		if (resetSortingSignal === undefined) return;
		setSorting([]);
		orderRef.current.lastEmittedOrder = null;
		// Suppress the next sort-to-order emission that may be caused by this reset.
		orderRef.current.skipNextPush = true;
	}, [resetSortingSignal]);

	// Optionally, push the current sorted row order upwards.
	// biome-ignore lint/correctness/useExhaustiveDependencies: sortToOrder.onOrderChange stable.
	useEffect(() => {
		if (!sortToOrder.enabled || !('onOrderChange' in sortToOrder)) return;

		// If a reset just happened, skip this cycle once.
		if (orderRef.current.skipNextPush) {
			orderRef.current.skipNextPush = false;
			return;
		}

		// Compute current visible row order according to sorting.
		const ids = table.getRowModel().rows.map((r) => r.id);
		const key = ids.join('\u0001');
		if (orderRef.current.lastEmittedOrder !== key) {
			orderRef.current.lastEmittedOrder = key;
			sortToOrder.onOrderChange(ids);
		}
	}, [sorting, data]);

	const rows = table.getRowModel().rows;

	const tableElement = (
		<Table>
			<TableHeader>
				{table.getHeaderGroups().map((headerGroup) => (
					<TableRow key={headerGroup.id}>
						{dnd.enabled && <TableHead className="w-8" />}
						{headerGroup.headers
							.filter((header) => header.column.getIsVisible())
							.map((header) => {
								return (
									<TableHead key={header.id}>
										{header.isPlaceholder ? null : (
											<FlexRender header={header} />
										)}
									</TableHead>
								);
							})}
					</TableRow>
				))}
			</TableHeader>
			<TableBody>
				{rows?.length ? (
					rows.map((row) =>
						dnd.enabled ? (
							<SortableRow
								cells={row.getVisibleCells()}
								getRowClassName={getRowClassName}
								key={row.id}
								row={row}
							/>
						) : (
							<TableRow
								className={cn('odd:bg-muted/30', getRowClassName?.(row))}
								data-service-id={row.id}
								key={row.id}
							>
								{row.getVisibleCells().map((cell) => (
									<TableCell key={cell.id}>
										<FlexRender cell={cell} />
									</TableCell>
								))}
							</TableRow>
						),
					)
				) : (
					<TableRow>
						<TableCell
							className="h-24 text-center"
							colSpan={
								(dnd.enabled ? 1 : 0) + table.getVisibleLeafColumns().length
							}
						>
							{noDataMessage ?? 'No results.'}
						</TableCell>
					</TableRow>
				)}
			</TableBody>
		</Table>
	);

	return (
		<div className="overflow-hidden rounded-md border">
			{dnd.enabled ? (
				<DndContext
					autoScroll={{
						acceleration: 100,
						enabled: true,
						interval: 5,
						threshold: { x: 0.2, y: 0.15 },
					}}
					collisionDetection={closestCenter}
					onDragEnd={(e) => {
						setSorting([]);
						dnd.onDragEnd(e);
					}}
					sensors={dnd.sensors}
				>
					<SortableContext items={table.getRowModel().rows.map((r) => r.id)}>
						{tableElement}
					</SortableContext>
				</DndContext>
			) : (
				tableElement
			)}
		</div>
	);
};
