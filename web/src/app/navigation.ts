// Job identifiers name each top-level workspace in the application shell.
// Only one job is rendered at a time so each screen stays focused.
export type JobId = 'projects' | 'database' | 'script' | 'designer' | 'preview' | 'runtime'

// Job describes one sidebar entry: its identity, copy, and icon geometry.
export interface Job {
  id: JobId
  label: string
  caption: string
  eyebrow: string
  description: string
  icon: string[]
}

// jobs is the ordered list of workspaces shown in the side toolbar. The order
// follows the authoring flow: manage a project, connect data, script, design,
// preview, then run.
export const jobs: Job[] = [
  {
    id: 'projects',
    label: 'Projects',
    caption: 'Open, save, close',
    eyebrow: 'Workspace',
    description: 'Manage the active project file, open recent work, or start something new.',
    icon: ['M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z'],
  },
  {
    id: 'database',
    label: 'Database',
    caption: 'Connect and edit records',
    eyebrow: 'Data',
    description: 'Connect an engine, browse tables, and edit records with safe, batched writes.',
    icon: [
      'M4 6c0-1.66 3.58-3 8-3s8 1.34 8 3-3.58 3-8 3-8-1.34-8-3z',
      'M4 6v12c0 1.66 3.58 3 8 3s8-1.34 8-3V6',
      'M4 12c0 1.66 3.58 3 8 3s8-1.34 8-3',
    ],
  },
  {
    id: 'script',
    label: 'Script',
    caption: 'Automate with JS',
    eyebrow: 'Automation',
    description: 'Run JavaScript against the same services that power the GUI and CLI.',
    icon: ['m8 8-4 4 4 4', 'm16 8 4 4-4 4', 'm13 5-2 14'],
  },
  {
    id: 'designer',
    label: 'Designer',
    caption: 'Compose layouts',
    eyebrow: 'Build',
    description: 'Drag components onto the canvas, snap to the grid, and edit their properties.',
    icon: ['M4 5a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2z', 'M4 9h16', 'M9 9v12'],
  },
  {
    id: 'preview',
    label: 'Preview',
    caption: 'Validate and render',
    eyebrow: 'Inspect',
    description: 'Validate layout JSON, bind record data, and preview it at a target width.',
    icon: [
      'M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z',
      'M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6z',
    ],
  },
  {
    id: 'runtime',
    label: 'Run',
    caption: 'Open a live screen',
    eyebrow: 'Execute',
    description: 'Open a saved layout as a working screen with forms and record actions.',
    icon: ['M4 12a8 8 0 1 0 16 0 8 8 0 1 0-16 0z', 'M10 8.5v7l6-3.5z'],
  },
]
