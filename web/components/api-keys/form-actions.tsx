import { Icon } from "@/components/icon";
import { Button } from "@/components/ui/button";

export const FormActions = ({
  busy,
  submit,
  onCancel
}: {
  busy: boolean;
  submit: string;
  onCancel: () => void;
}) => {
  return (
    <div className="flex flex-wrap justify-end gap-2">
      <Button
        type="button"
        variant="plain"
        size="small"
        disabled={busy}
        onClick={onCancel}
      >
        Cancel
      </Button>
      <Button type="submit" variant="primary" size="small" disabled={busy}>
        {busy && <Icon name="spinner" className="motion-safe:animate-spin" />}
        {submit}
      </Button>
    </div>
  );
};
