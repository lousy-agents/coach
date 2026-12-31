import type { API, Project } from "typescript/unstable/sync";
import type { FileSystem } from "typescript/unstable/fs";

export interface CompilerSession {
  openProjects(configPaths: readonly string[]): readonly Project[];
  close(): void;
}

/** Starts a compiler that reads only through `fs`, running the native executable Coach resolved. */
export type StartSession = (fs: FileSystem, tsserverPath: string) => CompilerSession;

export function unstableApiSession(ApiCtor: typeof API): StartSession {
  return (fs, tsserverPath) => {
    const api = new ApiCtor({ fs, tsserverPath });
    return {
      openProjects: (configPaths) => api.updateSnapshot({ openProjects: [...configPaths] }).getProjects(),
      close: () => api.close(),
    };
  };
}
