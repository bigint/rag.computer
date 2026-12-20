import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { AutoRefresh } from "@/components/auto-refresh";
import { useCrumbs } from "@/components/crumbs";
import { PageHeader } from "@/components/page";
import { Pending } from "@/components/pending";
import { Card, CardFooter, CardHeader } from "@/components/ui/card";
import { EmptyRow, Table, TableWrap } from "@/components/ui/table";
import { AdminsOnly } from "@/components/users/admins-only";
import { queries } from "@/lib/api/queries";
import { userQueries } from "@/lib/api/queries-users";
import type { Role, User } from "@/lib/api/types";
import { roleNames } from "@/lib/role";
import { pluralize } from "@/lib/text";
import { AddUserButton } from "./add-user";
import { UserRow } from "./user-row";

type RoleFilter = Role | "";

const matches = (user: User, text: string, role: RoleFilter): boolean => {
  if (role && user.role !== role) return false;
  const needle = text.trim().toLowerCase();
  if (!needle) return true;
  return (
    user.email.toLowerCase().includes(needle) ||
    user.display_name.toLowerCase().includes(needle)
  );
};

export const UsersView = () => {
  useCrumbs([{ label: "Users", href: "/users" }]);
  const me = useQuery(queries.me());
  const admin = me.data?.user.role === "admin";
  const users = useQuery({ ...userQueries.list(), enabled: admin });
  if (me.data && !admin) {
    return (
      <AdminsOnly title="Users" icon="users">
        Only admins can add, change and remove users.
      </AdminsOnly>
    );
  }
  if (!me.data || !users.data) return <Pending queries={[me, users]} />;
  return (
    <UsersPage
      users={users.data.users}
      more={users.data.next_cursor !== null}
      myId={me.data.user.id}
    />
  );
};

const UsersPage = ({
  users,
  more,
  myId
}: {
  users: User[];
  more: boolean;
  myId: string;
}) => {
  const [text, setText] = useState("");
  const [role, setRole] = useState<RoleFilter>("");
  const admins = users.filter((u) => u.role === "admin").length;
  const shown = users.filter((u) => matches(u, text, role));
  return (
    <div data-wide="" className="flex flex-col gap-5">
      <AutoRefresh topics={["users"]} />
      <PageHeader
        title="Users"
        meta={
          <span>
            {pluralize(users.length, "user")}, {pluralize(admins, "admin")}.
            Admins manage keys, webhooks, connectors and settings; members use
            collections, search and chat.
          </span>
        }
      >
        <AddUserButton />
      </PageHeader>
      <Card as="section" aria-labelledby="h-users" className="min-w-0">
        <CardHeader id="h-users" title="People">
          <search className="flex flex-wrap items-center gap-2" data-dense="">
            <input
              type="search"
              aria-label="Filter by name or email"
              placeholder="Name or email"
              value={text}
              onChange={(e) => setText(e.currentTarget.value)}
            />
            <select
              aria-label="Role"
              value={role}
              onChange={(e) => setRole(e.currentTarget.value as RoleFilter)}
            >
              <option value="">Any role</option>
              <option value="admin">{roleNames.admin}</option>
              <option value="member">{roleNames.member}</option>
            </select>
            <span className="text-xs font-normal text-ink-muted">
              Showing {pluralize(shown.length, "user")}
            </span>
          </search>
        </CardHeader>
        <TableWrap flush>
          <Table className="w-full">
            <thead>
              <tr>
                <th scope="col">User</th>
                <th scope="col">Role</th>
                <th scope="col">Last sign-in</th>
                <th scope="col">Added</th>
                <th scope="col">
                  <span className="sr-only">Actions</span>
                </th>
              </tr>
            </thead>
            <tbody>
              {shown.map((user) => (
                <UserRow key={user.id} user={user} you={user.id === myId} />
              ))}
              {shown.length === 0 && (
                <EmptyRow columns={5}>No users match.</EmptyRow>
              )}
            </tbody>
          </Table>
        </TableWrap>
        <CardFooter>
          {more
            ? "Showing the first 200 users."
            : "Change your own name, email and password in Settings → Account."}
        </CardFooter>
      </Card>
    </div>
  );
};
