import { Button as ButtonPrimitive } from "@base-ui/react/button";
import { mergeProps } from "react-aria/mergeProps";
import { useFocusRing } from "react-aria/useFocusRing";
import { useHover } from "react-aria/useHover";
import { usePress } from "react-aria/usePress";

import { CircularProgress } from "../circular-progress";
import { buttonStyles } from "./styles";
import { dataAttr } from "../utils/attr";
import { cn } from "../utils/cn";

import type { VariantProps } from "tailwind-variants";

type ButtonVariantProps = VariantProps<typeof buttonStyles>;

export const Button = (props: Button.Props) => {
  const {
    color,
    size,
    variant,
    isLoading,
    className,
    children,
    radius,
    disabled,
    onClick,
    ...restProps
  } = props;

  const isDisabled = disabled || isLoading;

  const { isPressed, pressProps } = usePress({
    isDisabled,
    onClick(e) {
      onClick?.(e as any);
    },
  });
  const { isHovered, hoverProps } = useHover({ isDisabled });
  const { isFocusVisible, focusProps, isFocused } = useFocusRing({});
  const { ref, ...cleanRestProps } = restProps as any;
  return (
    <ButtonPrimitive
      ref={ref}
      data-focus-visible={dataAttr(isFocusVisible)}
      data-focused={dataAttr(isFocused)}
      data-hovered={dataAttr(isHovered)}
      data-pressed={dataAttr(isPressed)}
      disabled={isDisabled}
      {...mergeProps(pressProps, hoverProps, focusProps, cleanRestProps)}
      className={buttonStyles({
        color,
        size,
        variant,
        className: cn(className),
        radius,
      })}
    >
      {isLoading ? (
        <div className="absolute size-full bg-inherit rounded-inherit flex items-center justify-center">
          <CircularProgress className="scale-85" />
        </div>
      ) : null}
      {children}
    </ButtonPrimitive>
  );
};

export namespace Button {
  export interface Props extends ButtonPrimitive.Props, ButtonVariantProps {
    isLoading?: boolean;
  }
}
