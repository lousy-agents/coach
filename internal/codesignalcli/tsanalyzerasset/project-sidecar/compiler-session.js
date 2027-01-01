export function unstableApiSession(ApiCtor) {
    return (fs, tsserverPath) => {
        const api = new ApiCtor({ fs, tsserverPath });
        return {
            openProjects: (configPaths) => api.updateSnapshot({ openProjects: [...configPaths] }).getProjects(),
            close: () => api.close(),
        };
    };
}
/** 7.1 keeps a project's root files and options under its parsed command line; the sidecar reads them off the project. */
export function stableApiSession(ApiCtor) {
    return (fs, tsserverPath) => {
        const api = new ApiCtor({ fs, tsserverPath });
        return {
            openProjects: (configPaths) => api
                .createSnapshot({ openProjects: [...configPaths] })
                .getProjects()
                .map((project) => Object.assign(project, { rootFiles: project.parsedCommandLine.fileNames, compilerOptions: project.parsedCommandLine.options })),
            close: () => api.close(),
        };
    };
}
//# sourceMappingURL=compiler-session.js.map