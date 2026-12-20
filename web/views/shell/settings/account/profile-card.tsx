import { Avatar } from "@/components/avatar";
import { TimeAgo } from "@/components/page";
import { Card, CardBody, CardFooter, CardHeader } from "@/components/ui/card";
import { Facts } from "@/components/ui/facts";
import type { User } from "@/lib/api/types";
import { roleNames } from "@/lib/role";

export const ProfileCard = ({ user }: { user: User }) => {
  return (
    <Card as="section" aria-labelledby="h-profile" className="min-w-0">
      <CardHeader id="h-profile" title="Profile" />
      <CardBody>
        <div className="flex items-center gap-3">
          <Avatar name={user.display_name} email={user.email} />
          <div className="min-w-0">
            <div className="truncate font-medium">{user.display_name}</div>
            <div className="truncate text-xs text-ink-muted">{user.email}</div>
          </div>
        </div>
        <Facts>
          <dt>Role</dt>
          <dd>{roleNames[user.role]}</dd>
          <dt>Last sign in</dt>
          <dd>
            <TimeAgo time={user.last_login_at} />
          </dd>
          <dt>Member since</dt>
          <dd>
            <TimeAgo time={user.created_at} />
          </dd>
        </Facts>
      </CardBody>
      <CardFooter>
        An admin changes names, emails and roles under Users.
      </CardFooter>
    </Card>
  );
};
