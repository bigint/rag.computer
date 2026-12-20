import { useRouter } from "@tanstack/react-router";

type LinkProps = Omit<React.ComponentProps<"a">, "href"> & { href: string };

export const Link = ({ href, onClick, ...props }: LinkProps) => {
  const router = useRouter();
  return (
    <a
      {...props}
      href={href}
      onClick={(event) => {
        onClick?.(event);
        if (
          event.defaultPrevented ||
          event.button !== 0 ||
          event.metaKey ||
          event.ctrlKey ||
          event.shiftKey ||
          event.altKey ||
          (props.target && props.target !== "_self") ||
          props.download !== undefined
        )
          return;
        const url = new URL(href, window.location.href);
        if (url.origin !== window.location.origin) return;
        event.preventDefault();
        void router.navigate({ href: url.pathname + url.search + url.hash });
      }}
    />
  );
};
