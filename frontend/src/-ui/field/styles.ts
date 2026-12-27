import { tv, type VariantProps } from "tailwind-variants";

export const fieldStyles = tv({
  slots: {
    root: "flex group gap-1",
    control: "",
    content: "flex flex-col gap-0.5",
    error: "text-sm text-danger",
    description: "text-xs mt-1 text-foreground-secondary",
    label:
      "text-sm font-medium text-foreground group-data-disabled:status-disabled mb-0.5",
  },
  variants: {
    orientation: {
      vertical: { root: "flex-col" },
      horizontal: { root: "flex-row" },
    },
    layout: {
      stacked: {},
      inset: {
        label: "pl-3",
        description: "pl-3",
        error: "pl-3",
      },
    },
  },
  defaultVariants: {
    orientation: "vertical",
    layout: "inset",
  },
});

export type FieldVariants = VariantProps<typeof fieldStyles>;
