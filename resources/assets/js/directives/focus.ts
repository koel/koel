import type { Directive } from 'vue'

const formControls = 'input, textarea, select'

export const focus: Directive = {
  mounted: (el: HTMLElement) => {
    const target =
      el.matches(formControls) || el.hasAttribute('tabindex') ? el : el.querySelector<HTMLElement>(formControls)
    ;(target ?? el).focus()
  },
}
