import { Link } from "@/components/link";
import { cx } from "@/lib/cx";

type ButtonVariant =
  "default" | "primary" | "danger" | "plain" | "plain-danger";
type ButtonSize = "default" | "small" | "icon";

const variants: Record<ButtonVariant, string> = {
  default: "border-line-strong bg-surface text-ink hover:bg-raised",
  primary: "border-transparent bg-accent text-accent-ink hover:bg-accent/85",
  danger: "border-line-strong bg-surface text-bad hover:bg-bad-soft",
  plain:
    "border-transparent bg-transparent text-ink-muted hover:bg-raised hover:text-ink",
  "plain-danger":
    "border-transparent bg-transparent text-ink-muted hover:bg-bad-soft hover:text-bad"
};

const sizes: Record<ButtonSize, string> = {
  default: "h-8 gap-1.5 px-3 text-sm",
  small: "h-7 gap-1 px-2.5 text-xs",
  icon: "size-8 gap-1.5 p-0 text-sm"
};

const pressedLook =
  "aria-pressed:border-accent/40 aria-pressed:bg-accent-soft aria-pressed:text-accent-strong";

export const buttonClass = (
  variant: ButtonVariant = "default",
  size: ButtonSize = "default",
  block = false,
  toggle = false
): string => {
  return cx(
    "inline-flex cursor-pointer items-center justify-center rounded-md border font-medium whitespace-nowrap transition-colors duration-100 disabled:pointer-events-none disabled:opacity-50 icons:size-4",
    variants[variant],
    sizes[size],
    block && "w-full",
    toggle && pressedLook
  );
};

type Look = {
  variant?: ButtonVariant;
  size?: ButtonSize;
  block?: boolean;
  className?: string;
};

export type ButtonProps = Look & {
  pressed?: boolean;
} & Omit<React.ComponentProps<"button">, "aria-pressed">;

export const Button = ({
  variant,
  size,
  block,
  pressed,
  className,
  ...props
}: ButtonProps) => {
  return (
    <button
      {...props}
      aria-pressed={pressed}
      className={cx(
        buttonClass(variant, size, block, pressed !== undefined),
        className
      )}
    />
  );
};

type ButtonLinkProps = Look & React.ComponentProps<typeof Link>;

export const ButtonLink = ({
  variant,
  size,
  block,
  className,
  ...props
}: ButtonLinkProps) => {
  return (
    <Link
      className={cx(buttonClass(variant, size, block), className)}
      {...props}
    />
  );
};
