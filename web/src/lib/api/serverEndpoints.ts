import { api, unwrap, type FolderListing } from "./client";

/** Folders inside a folder on the server. Omit the path for the root. */
export const browseServerFolders = async (path?: string): Promise<FolderListing> =>
  unwrap(await api.GET("/server/browse", { params: { query: path ? { path } : {} } }));
