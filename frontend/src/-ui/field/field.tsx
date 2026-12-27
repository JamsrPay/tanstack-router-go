import { Field as FieldPrimitive } from "@base-ui/react/field";

import { createContext, use, useMemo } from "react";
import { cn } from "../utils/cn";
import { fieldStyles, type FieldVariants } from "./styles";

const FieldContext = createContext<{
  styles: ReturnType<typeof fieldStyles>;
} | null>(null);

const useFieldContext = () => {
  const ctx = use(FieldContext);
  if (!ctx) {
    throw new Error("useFieldContext must be used within a Field");
  }
  return ctx;
};

export const FieldRoot = (props: FieldRoot.Props) => {
  const { className, orientation = "vertical", layout, ...restProps } = props;
  const styles = fieldStyles({ orientation, layout });

  const context = useMemo(() => ({ styles }), [styles]);
  return (
    <FieldContext value={context}>
      <FieldPrimitive.Root
        className={styles.root({ className: cn(className) })}
        {...restProps}
      />
    </FieldContext>
  );
};
export namespace FieldRoot {
  export interface Props extends FieldPrimitive.Root.Props, FieldVariants {
    orientation?: "vertical" | "horizontal";
  }
}

export const FieldControl = (props: FieldPrimitive.Control.Props) => {
  const { className, ...restProps } = props;
  const { styles } = useFieldContext();
  return (
    <FieldPrimitive.Control
      className={styles.control({ className: cn(className) })}
      {...restProps}
    />
  );
};

export const FieldError = (props: FieldPrimitive.Error.Props) => {
  const { className, ...restProps } = props;
  const { styles } = useFieldContext();
  return (
    <FieldPrimitive.Error
      className={styles.error({ className: cn(className) })}
      {...restProps}
    />
  );
};

export const FieldDescription = (props: FieldPrimitive.Description.Props) => {
  const { className, ...restProps } = props;
  const { styles } = useFieldContext();
  return (
    <FieldPrimitive.Description
      className={styles.description({ className: cn(className) })}
      {...restProps}
    />
  );
};

export const FieldLabel = (props: FieldPrimitive.Label.Props) => {
  const { className, ...restProps } = props;
  const { styles } = useFieldContext();
  return (
    <FieldPrimitive.Label
      className={styles.label({ className: cn(className) })}
      {...restProps}
    />
  );
};

export const FieldContent = (props: FieldContent.Props) => {
  const { className, ...restProps } = props;
  const { styles } = useFieldContext();
  return (
    <div
      className={styles.content({ className: cn(className) })}
      {...restProps}
    />
  );
};

export namespace FieldContent {
  export interface Props extends React.ComponentProps<"div"> {}
}
