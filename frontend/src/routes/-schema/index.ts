import { z } from "zod";

export const createPaymentIntentSchema = z.object({
  pricingAmount: z
    .number({ error: "Amount is required" })
    .nullable()
    .refine(
      (value): value is number =>
        typeof value === "number" && Number.isFinite(value) && value > 0,
      "Amount is required",
    )
    .transform((value) => String(value)),
  pricingCurrency: z.string().min(1, "Currency is required"),
});

export type CreatePaymentIntentFormValues = z.output<
  typeof createPaymentIntentSchema
>;
