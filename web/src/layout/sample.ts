import type { Layout } from '../service'

/** A sample layout exercising every built-in component, a field binding, and a mobile override. */
export const sampleLayout: Layout = {
  version: 3,
  name: 'Person card',
  actions: {
    edit: { type: 'navigate', layout: 'person-edit' },
  },
  components: [
    {
      id: 'title',
      type: 'heading',
      rect: { x: 24, y: 20, w: 340, h: 44 },
      props: { text: 'Person', level: 1 },
    },
    {
      id: 'name',
      type: 'text',
      rect: { x: 24, y: 72, w: 340, h: 28 },
      props: { align: 'left' },
      binding: { source: 'field', field: 'name' },
      responsive: { mobile: { rect: { x: 16, y: 64, w: 300, h: 26 } } },
    },
    {
      id: 'age',
      type: 'number',
      rect: { x: 24, y: 108, w: 160, h: 28 },
      props: { label: 'Age' },
      binding: { source: 'field', field: 'age' },
    },
    {
      id: 'joined',
      type: 'date',
      rect: { x: 200, y: 108, w: 180, h: 28 },
      props: { label: 'Joined' },
      binding: { source: 'field', field: 'joined' },
      responsive: { mobile: { rect: { x: 16, y: 140, w: 300, h: 26 } } },
    },
    {
      id: 'active',
      type: 'checkbox',
      rect: { x: 24, y: 148, w: 160, h: 28 },
      props: { label: 'Active' },
      binding: { source: 'field', field: 'active' },
    },
    {
      id: 'avatar',
      type: 'image',
      rect: { x: 392, y: 72, w: 120, h: 120 },
      props: { alt: 'Avatar', fit: 'cover' },
      binding: { source: 'field', field: 'avatar' },
      responsive: { mobile: { visible: false } },
    },
    {
      id: 'divider',
      type: 'divider',
      rect: { x: 24, y: 196, w: 488, h: 1 },
      responsive: { mobile: { rect: { x: 16, y: 184, w: 300, h: 1 } } },
    },
    {
      id: 'action',
      type: 'button',
      rect: { x: 24, y: 212, w: 140, h: 36 },
      props: { label: 'Edit', variant: 'primary' },
      actionId: 'edit',
      responsive: { mobile: { rect: { x: 16, y: 200, w: 140, h: 36 } } },
    },
    {
      id: 'email',
      type: 'field',
      rect: { x: 24, y: 260, w: 240, h: 32 },
      props: {
        field: 'email',
        label: 'Email',
        inputType: 'text',
        placeholder: 'name@example.com',
        required: true,
        pattern: '^[^@\\s]+@[^@\\s]+$',
      },
      responsive: { mobile: { rect: { x: 16, y: 248, w: 240, h: 32 } } },
    },
  ],
}

/** Sample record data bound into the sample layout. */
export const sampleData: Record<string, unknown> = {
  name: 'Ada Lovelace',
  age: 36,
  joined: '2026-01-02',
  active: true,
  avatar: '/favicon.svg',
  email: 'ada@example.com',
}
