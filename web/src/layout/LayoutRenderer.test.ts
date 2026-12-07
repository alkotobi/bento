import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import LayoutRenderer from './LayoutRenderer.vue'
import type { LayoutRenderModel, LayoutRenderNode } from '../service'

function node(partial: Partial<LayoutRenderNode> & { id: string; type: string }): LayoutRenderNode {
  return {
    props: {},
    rect: { x: 0, y: 0, w: 100, h: 20 },
    visible: true,
    bound: false,
    ...partial,
  }
}

function model(nodes: LayoutRenderNode[]): LayoutRenderModel {
  return { version: 1, breakpoint: 'desktop', width: 600, nodes }
}

describe('LayoutRenderer', () => {
  it('renders every built-in component type', () => {
    const wrapper = mount(LayoutRenderer, {
      props: {
        model: model([
          node({ id: 'h', type: 'heading', props: { text: 'Title', level: 1 } }),
          node({ id: 't', type: 'text', props: { text: 'Body' } }),
          node({ id: 'n', type: 'number', props: { value: 36, decimals: 2, label: 'Age' } }),
          node({ id: 'd', type: 'date', props: { value: '2026-01-02T00:00:00Z', format: 'date' } }),
          node({ id: 'c', type: 'checkbox', props: { checked: true, label: 'Active' } }),
          node({ id: 'i', type: 'image', props: { src: '/x.png', alt: 'A' } }),
          node({ id: 'b', type: 'button', props: { label: 'Edit' } }),
          node({ id: 'v', type: 'divider' }),
        ]),
      },
    })

    expect(wrapper.find('[data-layout-node="h"] h1').text()).toBe('Title')
    expect(wrapper.find('[data-layout-node="t"]').text()).toBe('Body')
    expect(wrapper.find('[data-layout-node="n"]').text()).toContain('Age: 36.00')
    expect(wrapper.find('[data-layout-node="d"]').text()).toContain('2026-01-02')
    expect((wrapper.find('[data-layout-node="c"] input').element as HTMLInputElement).checked).toBe(true)
    expect(wrapper.find('[data-layout-node="i"] img').attributes('src')).toBe('/x.png')
    expect(wrapper.find('[data-layout-node="b"] button').text()).toBe('Edit')
    expect(wrapper.find('[data-layout-node="v"] .layout-divider').exists()).toBe(true)
  })

  it('hides invisible nodes and falls back for unknown types', () => {
    const wrapper = mount(LayoutRenderer, {
      props: {
        model: model([
          node({ id: 'hidden', type: 'text', props: { text: 'Secret' }, visible: false }),
          node({ id: 'mystery', type: 'mystery' }),
        ]),
      },
    })

    expect(wrapper.find('[data-layout-node="hidden"]').exists()).toBe(false)
    expect(wrapper.find('[data-layout-node="mystery"]').text()).toContain('mystery')
  })

  it('positions nodes from the resolved rect and marks bound nodes', () => {
    const wrapper = mount(LayoutRenderer, {
      props: {
        model: model([
          node({ id: 'n', type: 'text', props: { text: 'x' }, bound: true, rect: { x: 10, y: 20, w: 30, h: 40 } }),
        ]),
      },
    })

    const element = wrapper.find('[data-layout-node="n"]')
    expect(element.attributes('style')).toContain('left: 10px')
    expect(element.attributes('data-layout-bound')).toBe('true')
  })
})
