import { tv } from "tailwind-variants";

import type { VariantProps } from "tailwind-variants";

export const textStyles = tv({
  base: "transition-colors cursor-default",
  variants: {
    variant: {
      paragraph: "text-base",
      paragraph2: "text-sm",
      body1: "text-md",
      body2: "text-lg",
      body3: "text-xl",
      body4: "text-2xl",
      body5: "text-3xl",
      body6: "text-4xl leading-tight",
      body7: "text-5xl leading-tight",
      body8: "text-6xl leading-tight",
      lead: "text-2xs",
      caption: "text-xs",
      inherit: "",
    },
    leading: {
      none: "leading-none",
      md: "leading-[1.7]",
    },
  },
  compoundVariants: [
    {
      variant: ["body1", "body2", "body3", "body4"],
      className: "font-normal",
    },
    {
      variant: ["body5", "body6", "body7"],
      className: "font-medium",
    },
  ],
});

export type TextVariants = VariantProps<typeof textStyles>;
