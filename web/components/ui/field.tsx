import { cloneElement, isValidElement } from "react";
import { FieldErrors } from "@/components/form-errors";
import { cx } from "@/lib/cx";

type Errors = Record<string, string[]>;

const label = "text-xs font-medium text-ink-muted";

const layouts = {
  stack: "flex-col",
  columns: "grid grid-cols-1 @2xs:grid-cols-2 @md:grid-cols-3"
};

export const Fields = ({
  layout = "stack",
  children
}: {
  layout?: keyof typeof layouts;
  children: React.ReactNode;
}) => {
  const group = (
    <div
      className={cx(layout !== "columns" && "flex", layouts[layout], "gap-4")}
    >
      {children}
    </div>
  );
  return layout === "columns" ? (
    <div className="@container">{group}</div>
  ) : (
    group
  );
};

export const Hint = ({
  id,
  children
}: {
  id?: string;
  children: React.ReactNode;
}) => {
  return (
    <p id={id} className="text-xs text-ink-muted">
      {children}
    </p>
  );
};

export const Field = ({
  label: text,
  hint,
  name,
  htmlFor,
  errors,
  className,
  children
}: {
  label: React.ReactNode;
  hint?: React.ReactNode;
  name: string;
  htmlFor?: string;
  errors?: Errors;
  className?: string;
  children: React.ReactNode;
}) => {
  const errorId = `${htmlFor ?? name}-error`;
  const hintId = `${htmlFor ?? name}-hint`;
  const failing = Boolean(errors?.[name]?.length);
  const plain =
    isValidElement<Record<string, unknown>>(children) &&
    typeof children.type === "string";
  const control =
    plain && (hint || failing)
      ? cloneElement(children, {
          "aria-invalid": failing
            ? (children.props["aria-invalid"] ?? true)
            : children.props["aria-invalid"],
          "aria-describedby":
            cx(
              children.props["aria-describedby"] as string | undefined,
              hint ? hintId : null,
              failing && errorId
            ) || undefined
        })
      : children;
  return (
    <div className={cx("flex flex-col gap-1", className)}>
      <label htmlFor={htmlFor ?? name} className={label}>
        {text}
      </label>
      {control}
      {hint && <Hint id={hintId}>{hint}</Hint>}
      <FieldErrors errors={errors} name={name} id={errorId} />
    </div>
  );
};

export const Check = ({
  align = "start",
  children
}: {
  align?: "start" | "center";
  children: React.ReactNode;
}) => {
  return (
    // biome-ignore lint/a11y/noLabelWithoutControl: children carry the checkbox or radio this label wraps
    <label
      className={cx(
        "flex gap-2 text-sm",
        align === "center" ? "items-center" : "items-start"
      )}
    >
      {children}
    </label>
  );
};
