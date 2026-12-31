export function unstableApiSession(ApiCtor) {
    return (fs, tsserverPath) => {
        const api = new ApiCtor({ fs, tsserverPath });
        return {
            openProjects: (configPaths) => api.updateSnapshot({ openProjects: [...configPaths] }).getProjects(),
            close: () => api.close(),
        };
    };
}
//# sourceMappingURL=compiler-session.js.map