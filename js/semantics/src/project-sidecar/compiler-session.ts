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

interface StableApi {
  createSnapshot(params: { openProjects: string[] }): { getProjects(): readonly StableProject[] };
  close(): void;
}

interface StableProject {
  parsedCommandLine: { fileNames: readonly string[]; options: unknown };
}

/** 7.1 keeps a project's root files and options under its parsed command line; the sidecar reads them off the project. */
export function stableApiSession(ApiCtor: new (options: { fs: unknown; tsserverPath: string }) => StableApi): StartSession {
  return (fs, tsserverPath) => {
    const api = new ApiCtor({ fs, tsserverPath });
    return {
      openProjects: (configPaths) =>
        api
          .createSnapshot({ openProjects: [...configPaths] })
          .getProjects()
          .map((project) => Object.assign(project, { rootFiles: project.parsedCommandLine.fileNames, compilerOptions: project.parsedCommandLine.options }) as unknown as Project),
      close: () => api.close(),
    };
  };
}
