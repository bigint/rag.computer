import { CopyButton } from "@/components/copy-button";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";

export const OneTimeSecret = ({
  title,
  secret,
  label,
  onDone,
  children
}: {
  title: string;
  secret: string;
  label: string;
  onDone: () => void;
  children?: React.ReactNode;
}) => {
  return (
    <Alert
      tone="ok"
      title={title}
      actions={
        <>
          <CopyButton text={secret} label={label} />
          <Button type="button" size="small" variant="plain" onClick={onDone}>
            Done
          </Button>
        </>
      }
    >
      <p>Copy it now. It isn't shown again.</p>
      <code className="block rounded-md border border-ok-line bg-canvas px-2.5 py-1.5 break-all text-ink">
        {secret}
      </code>
      {children}
    </Alert>
  );
};
