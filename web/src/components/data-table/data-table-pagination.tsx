// Copied from shadcn/ui apps/v4/app/(app)/examples/tasks/components/data-table-pagination.tsx @e6e247e (MIT);
// changed: Vietnamese words, the row count in place of the selection count, no rows-per-page select, the first and
// last page buttons only from `lg`.
import { type RowData } from "@tanstack/react-table"
import { ChevronLeft, ChevronRight, ChevronsLeft, ChevronsRight } from "lucide-react"

import { Button } from "@/components/ui/button"

import { type DataTableInstance } from "./data-table-features"

interface DataTablePaginationProps<TData extends RowData> {
  table: DataTableInstance<TData>
}

export function DataTablePagination<TData extends RowData>({ table }: DataTablePaginationProps<TData>) {
  return (
    <div className="flex items-center justify-between gap-4 px-2">
      <div className="flex-1 text-sm text-muted-foreground tabular-nums">
        {table.getFilteredRowModel().rows.length} dòng
      </div>
      <div className="flex items-center gap-6 lg:gap-8">
        <div className="flex items-center justify-center text-sm font-medium tabular-nums">
          Trang {table.state.pagination.pageIndex + 1} / {Math.max(table.getPageCount(), 1)}
        </div>
        <div className="flex items-center gap-2">
          <Button
            variant="outline"
            size="icon"
            className="hidden size-8 lg:flex"
            onClick={() => table.setPageIndex(0)}
            disabled={!table.getCanPreviousPage()}
          >
            <span className="sr-only">Trang đầu</span>
            <ChevronsLeft />
          </Button>
          <Button
            variant="outline"
            size="icon"
            className="size-10 sm:size-8"
            onClick={() => table.previousPage()}
            disabled={!table.getCanPreviousPage()}
          >
            <span className="sr-only">Trang trước</span>
            <ChevronLeft />
          </Button>
          <Button
            variant="outline"
            size="icon"
            className="size-10 sm:size-8"
            onClick={() => table.nextPage()}
            disabled={!table.getCanNextPage()}
          >
            <span className="sr-only">Trang sau</span>
            <ChevronRight />
          </Button>
          <Button
            variant="outline"
            size="icon"
            className="hidden size-8 lg:flex"
            onClick={() => table.setPageIndex(table.getPageCount() - 1)}
            disabled={!table.getCanNextPage()}
          >
            <span className="sr-only">Trang cuối</span>
            <ChevronsRight />
          </Button>
        </div>
      </div>
    </div>
  )
}
