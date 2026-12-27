import { tv } from "tailwind-variants";

import { dataFocusVisibleClasses, variantStyles } from "../utils/variants";

export const buttonStyles = tv({
  extend: variantStyles,
  base: [
    "cursor-interactive relative inline-flex py-2 px-4 justify-center items-center gap-2 shrink-0",
    "disabled:status-disabled",
    "font-medium data-pressed:scale-97 transition-[scale] duration-150",
    ...dataFocusVisibleClasses,
  ],
  variants: {
    variant: {
      soft: "ring-0.5 ring-inset",
      solid: "ring-0.5 ring-inset",
      text: "p-0!",
    },
    color: {
      primary: "ring-primary-active",
      secondary: "ring-secondary-active",
      default: "ring-border",
      success: "ring-success-active",
      warning: "ring-warning-active",
      danger: "ring-danger-active",
    },
    size: {
      xs: "min-w-12 gap-1 px-2 text-xs h-5 min-h-5",
      sm: "min-w-16 gap-1 px-3 text-xs h-6.5 min-h-6.5",
      md: "min-w-20 gap-2 px-4 text-sm h-8 min-h-8",
      lg: "min-w-30 gap-2 px-5 text-base h-9.5 min-h-9.5",
    },
    radius: {
      none: "rounded-none",
      sm: "rounded-sm",
      md: "rounded-md",
      lg: "rounded-lg",
      xl: "rounded-xl",
      "2xl": "rounded-2xl",
      full: "rounded-full",
    },
  },
  compoundVariants: [],
  defaultVariants: {
    variant: "solid",
    color: "default",
    size: "md",
    radius: "xl",
  },
});
