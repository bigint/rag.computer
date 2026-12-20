import { useState } from "react";
import { ConfirmButton } from "@/components/confirm-button";
import { TimeAgo } from "@/components/page";
import { Button } from "@/components/ui/button";
import { useAction } from "@/lib/api/action";
import type { Role, User } from "@/lib/api/types";
import { roleNames, roles } from "@/lib/role";
import { deleteUser, updateUser } from "./changes";
import { EditUserModal } from "./edit-user";
import { PasswordModal } from "./password-modal";

export const UserRow = ({ user, you }: { user: User; you: boolean }) => {
  const [editing, setEditing] = useState<"profile" | "password" | null>(null);
  const role = useAction({
    run: (next: Role) => updateUser(user.id, { role: next }),
    done: (changed) => ({
      notice: `${changed.email} is now ${roleNames[changed.role].toLowerCase()}.`
    }),
    alert: true
  });
  const remove = useAction({
    run: () => deleteUser(user.id),
    done: () => ({ notice: `${user.email} removed.` }),
    alert: true
  });
  const name = user.display_name || user.email;
  return (
    <tr>
      <th scope="row" className="font-normal">
        <div className="font-medium text-ink">
          {name}
          {you && (
            <span className="ms-2 text-xs font-normal text-ink-muted">you</span>
          )}
        </div>
        {user.display_name && (
          <div className="text-xs text-ink-muted">{user.email}</div>
        )}
      </th>
      <td data-dense="">
        {you ? (
          roleNames[user.role]
        ) : (
          <select
            aria-label={`Role of ${name}`}
            value={user.role}
            disabled={role.isPending}
            onChange={(e) => role.mutate(e.currentTarget.value as Role)}
            className="w-auto"
          >
            {roles.map((r) => (
              <option key={r} value={r}>
                {roleNames[r]}
              </option>
            ))}
          </select>
        )}
      </td>
      <td className="text-xs whitespace-nowrap">
        <TimeAgo time={user.last_login_at} />
      </td>
      <td className="text-xs whitespace-nowrap">
        <TimeAgo time={user.created_at} />
      </td>
      <td>
        {!you && (
          <div className="flex justify-end gap-2">
            <Button
              type="button"
              size="small"
              onClick={() => setEditing("profile")}
            >
              Edit
            </Button>
            <Button
              type="button"
              size="small"
              onClick={() => setEditing("password")}
            >
              Password
            </Button>
            <ConfirmButton
              variant="danger"
              size="small"
              message={`Remove ${name}?`}
              detail="They are signed out at once and can't sign in again. Their API keys and MCP servers stop working."
              disabled={remove.isPending}
              onConfirm={() => remove.mutate()}
            >
              Remove
            </ConfirmButton>
          </div>
        )}
        <EditUserModal
          user={user}
          open={editing === "profile"}
          onClose={() => setEditing(null)}
        />
        <PasswordModal
          user={user}
          open={editing === "password"}
          onClose={() => setEditing(null)}
        />
      </td>
    </tr>
  );
};
