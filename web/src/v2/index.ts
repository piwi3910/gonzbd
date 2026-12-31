// The v2 building blocks. Pages of the v2 design are built from these; README.md shows each one.
import "./v2.css";

export {
  PageHeader,
  type HeaderCrumb,
  type PageHeaderProps,
} from "./PageHeader.tsx";
export { Panel, type PanelProps } from "./Panel.tsx";
export { StatCard, StatStrip, type StatCardProps } from "./StatCard.tsx";
export {
  Grid,
  Col,
  defaultMd,
  type ColProps,
  type GridProps,
} from "./Grid.tsx";
export {
  ProtocolChip,
  asKind,
  KIND_ICON,
  KINDS,
  type ProtocolChipProps,
  type ProtocolKind,
} from "./ProtocolChip.tsx";
export {
  StatePill,
  pillLook,
  isSourceState,
  SOURCE_STATES,
  type PillState,
  type SourceState,
} from "./StatePill.tsx";
export {
  FilterBar,
  type FilterBarProps,
  type FilterOption,
} from "./FilterBar.tsx";
export { SplitView, type SplitViewProps } from "./SplitView.tsx";
export { DataTable, type Column, type DataTableProps } from "./DataTable.tsx";
export {
  EmptyBlock,
  LoadingBlock,
  ErrorBlock,
  type EmptyBlockProps,
  type ErrorBlockProps,
} from "./States.tsx";
export { DensityScope, useDensity, type Density } from "./density.tsx";
