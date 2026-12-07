import type { Component } from 'vue'
import ButtonNode from './nodes/ButtonNode.vue'
import CheckboxNode from './nodes/CheckboxNode.vue'
import DateNode from './nodes/DateNode.vue'
import DividerNode from './nodes/DividerNode.vue'
import FieldNode from './nodes/FieldNode.vue'
import HeadingNode from './nodes/HeadingNode.vue'
import ImageNode from './nodes/ImageNode.vue'
import NumberNode from './nodes/NumberNode.vue'
import TextNode from './nodes/TextNode.vue'
import UnknownNode from './nodes/UnknownNode.vue'

const renderers: Record<string, Component> = {
  heading: HeadingNode,
  text: TextNode,
  number: NumberNode,
  date: DateNode,
  checkbox: CheckboxNode,
  field: FieldNode,
  image: ImageNode,
  button: ButtonNode,
  divider: DividerNode,
}

/** Maps a layout component type to its Vue renderer, falling back for unknown types. */
export function rendererFor(type: string): Component {
  return renderers[type] ?? UnknownNode
}

/** Lists the component types the renderer knows about (mirrors the Go registry). */
export function rendererTypes(): string[] {
  return Object.keys(renderers)
}
