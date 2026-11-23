declare module 'react' {
  namespace React {
    type ComponentProps<T> = T extends keyof JSX.IntrinsicElements
      ? JSX.IntrinsicElements[T]
      : T extends (props: infer P) => any
      ? P
      : never
  }
  const React: {
    ComponentProps: React.ComponentProps<any>
  }
  export default React
  export = React
  export as namespace React
}

