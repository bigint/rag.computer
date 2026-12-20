import { useEffect, useState } from "react";
import { Icon } from "@/components/icon";
import { cx } from "@/lib/cx";

const initials = (name: string): string => {
  const words = name.match(/[\p{L}\p{N}]+/gu) ?? [];
  const letters =
    words.length > 1
      ? words
          .slice(0, 2)
          .map((word) => Array.from(word)[0])
          .join("")
      : Array.from(words[0] ?? "")
          .slice(0, 2)
          .join("");
  return letters.toUpperCase() || "?";
};

const avatarClass = (small = false): string => {
  return cx(
    "relative inline-grid shrink-0 place-items-center overflow-hidden rounded-full text-xs font-semibold",
    "bg-accent-soft text-accent-strong",
    small ? "size-6 icons:size-3.5" : "size-8"
  );
};

const gravatarUrl = async (email: string): Promise<string | null> => {
  if (!globalThis.crypto?.subtle) return null;
  const bytes = new TextEncoder().encode(email.trim().toLowerCase());
  const digest = await crypto.subtle.digest("SHA-256", bytes);
  const hash = Array.from(new Uint8Array(digest), (b) =>
    b.toString(16).padStart(2, "0")
  ).join("");
  return `https://gravatar.com/avatar/${hash}?s=80&d=404`;
};

const useGravatar = (email?: string): string | null => {
  const [url, setUrl] = useState<string | null>(null);
  useEffect(() => {
    setUrl(null);
    if (!email) return;
    let live = true;
    gravatarUrl(email).then((next) => {
      if (live) setUrl(next);
    });
    return () => {
      live = false;
    };
  }, [email]);
  return url;
};

export const Avatar = ({
  name,
  email,
  small
}: {
  name: string;
  email?: string;
  small?: boolean;
}) => {
  const url = useGravatar(email);
  const [failed, setFailed] = useState<string | null>(null);
  return (
    <span className={avatarClass(small)} aria-hidden="true">
      {initials(name)}
      {url && failed !== url && (
        // biome-ignore lint/performance/noImgElement: a 32px picture from Gravatar needs no optimizer round trip
        // biome-ignore lint/a11y/noNoninteractiveElementInteractions: onError drops a missing Gravatar, it is not an interaction
        <img
          src={url}
          alt=""
          referrerPolicy="no-referrer"
          className="absolute inset-0 size-full object-cover"
          onError={() => setFailed(url)}
        />
      )}
    </span>
  );
};

export const ActorAvatar = ({
  actor,
  email
}: {
  actor: string | null | undefined;
  email?: string | null;
}) => {
  if (actor == null) {
    return (
      <span className={avatarClass(true)} aria-hidden="true">
        <Icon name="logo" size={14} />
      </span>
    );
  }
  return <Avatar name={actor} email={email ?? undefined} small />;
};
