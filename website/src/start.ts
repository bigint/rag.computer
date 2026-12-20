import { createMiddleware, createStart } from "@tanstack/react-start";

const trailingSlash = createMiddleware({ type: "request" }).server(
  ({ request, next }) => {
    const url = new URL(request.url);
    if (url.pathname === "/" || !url.pathname.endsWith("/")) return next();
    const path = `/${url.pathname.replace(/^\/+|\/+$/g, "")}`;
    return new Response(null, {
      status: 308,
      headers: { Location: `${path}${url.search}` }
    });
  }
);

export const startInstance = createStart(() => ({
  requestMiddleware: [trailingSlash]
}));
