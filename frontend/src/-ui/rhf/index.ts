import { RHFField as RHFFieldRoot } from "./rhf-field";
import { RHFFieldError } from "./rhf-field-error";
import { RHFNumberField } from "./rhf-number-field";
import { RHFSelect } from "./rhf-select";

export const RHFField = Object.assign(RHFFieldRoot, {
  Root: RHFFieldRoot,
  FieldError: RHFFieldError,
  NumberField: RHFNumberField,
  Select: RHFSelect,
});

export namespace RHFField {
  export interface FieldError extends RHFFieldError.Props {}
}
