// The web client ships inside the server image, so it carries the server's
// version (ADR 0062). The build sets VITE_SKEIN_VERSION; a dev server has none.
export const WEB_VERSION: string = import.meta.env.VITE_SKEIN_VERSION ?? "dev";
