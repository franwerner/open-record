// Types for openrecord.js, the design system's components as Claude Design wrote them (untyped JavaScript).
import type { ComponentType } from 'react'

// biome-ignore lint: the components take the props the design gives them
type Any = ComponentType<any>
export declare const openrecord: Record<
  | 'Logo' | 'Pointer' | 'Seal' | 'Icon' | 'Button' | 'Input' | 'Select' | 'ToggleGroup' | 'Tabs' | 'CommandPalette'
  | 'StatusBadge' | 'StatusDot' | 'Pill' | 'ModelChip' | 'Delta' | 'StatCard' | 'Sparkline' | 'RunStrip' | 'PassBar'
  | 'CheckGrid' | 'CaseRow' | 'PassChart' | 'Scatter' | 'CaseField' | 'Tooltip' | 'Sheet' | 'Toast' | 'WarningBand'
  | 'CodeBlock' | 'InlineDiff' | 'AgentTimeline' | 'ChatBubble' | 'EmptyState' | 'HeroObject' | 'ParticleField'
  | 'CaseCard' | 'Constellation' | 'WorkflowDiagram' | 'PersonCard' | 'RunTimeline' | 'CheckMatrix' | 'Kbd',
  Any
> & { TONES: Record<string, unknown> }
export default openrecord
