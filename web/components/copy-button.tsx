import { Button, type ButtonProps } from "@/components/ui/button";
import { useCopy } from "@/lib/use-copy";
import { Icon } from "./icon";

export const CopyButton = ({
  text,
  label,
  ...props
}: {
  text: string;
  label: string;
} & Omit<ButtonProps, "type" | "size" | "onClick" | "children">) => {
  const { copied, copy } = useCopy();
  return (
    <>
      <Button
        type="button"
        size="small"
        onClick={() => void copy(text)}
        {...props}
      >
        <Icon name={copied ? "copied" : "copy"} />
        {copied ? "Copied" : label}
      </Button>
      <span role="status" className="sr-only">
        {copied ? "Copied" : ""}
      </span>
    </>
  );
};
