import { onMounted, onUnmounted } from 'vue'
import type { Ref } from 'vue'

/**
 * Simple animation composables using CSS transitions
 * Inspired by Framer Motion but native to Vue
 */

export function useFade(element: Ref<HTMLElement | undefined>) {
  onMounted(() => {
    if (element.value) {
      element.value.style.transition = 'opacity 0.3s ease-in-out'
      requestAnimationFrame(() => {
        if (element.value) {
          element.value.style.opacity = '1'
        }
      })
    }
  })
}

export function useSlide(
  element: Ref<HTMLElement | undefined>,
  direction: 'left' | 'right' | 'up' | 'down' = 'left',
) {
  onMounted(() => {
    if (element.value) {
      const startPosition = {
        left: 'translateX(-100%)',
        right: 'translateX(100%)',
        up: 'translateY(-100%)',
        down: 'translateY(100%)',
      }[direction]

      element.value.style.transform = startPosition
      element.value.style.transition = 'transform 0.3s ease-out'

      requestAnimationFrame(() => {
        if (element.value) {
          element.value.style.transform = 'translate(0, 0)'
        }
      })
    }
  })

  onUnmounted(() => {
    if (element.value) {
      element.value.style.transform = ''
      element.value.style.transition = ''
    }
  })
}

export function useScale(element: Ref<HTMLElement | undefined>, delay: number = 0) {
  onMounted(() => {
    if (element.value) {
      element.value.style.transform = 'scale(0)'
      element.value.style.transition = `transform 0.3s ease-out ${delay}ms`

      requestAnimationFrame(() => {
        if (element.value) {
          element.value.style.transform = 'scale(1)'
        }
      })
    }
  })
}

export function useStagger(selector: string, stagger: number = 100) {
  onMounted(() => {
    const elements = document.querySelectorAll(selector) as NodeListOf<HTMLElement>
    elements.forEach((element, index) => {
      element.style.opacity = '0'
      element.style.transition = `opacity 0.3s ease-out, transform 0.3s ease-out`
      element.style.transform = 'translateY(20px)'

      setTimeout(() => {
        element.style.opacity = '1'
        element.style.transform = 'translateY(0)'
      }, index * stagger)
    })
  })
}

/**
 * Hook for simple hover animations
 */
export function useHover(
  element: Ref<HTMLElement | undefined>,
  onEnter: () => void,
  onLeave: () => void,
) {
  onMounted(() => {
    if (element.value) {
      element.value.addEventListener('mouseenter', onEnter)
      element.value.addEventListener('mouseleave', onLeave)
    }
  })

  onUnmounted(() => {
    if (element.value) {
      element.value.removeEventListener('mouseenter', onEnter)
      element.value.removeEventListener('mouseleave', onLeave)
    }
  })
}
