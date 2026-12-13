/**
 * The compiler asks the host for each standard library declaration file (lib.es5.d.ts and the rest) it needs. The snapshot has
 * none of them, and answers every other read outside the repository with a miss; this is the one read it adds.
 *
 * The bounds come from the published compiler, version 7.0.2: 108 files, the largest 2,349,483 bytes (lib.dom.d.ts). A file is
 * read at most once per request in practice, so the count leaves room for a project per tsconfig without leaving a scan able
 * to read without end.
 */
export declare const STANDARD_LIBRARY_MAX_BYTES: number;
export declare const STANDARD_LIBRARY_MAX_READS = 512;
export interface StandardLibraryBounds {
    readonly maxBytes: number;
    readonly maxReads: number;
}
/**
 * The directories the compiler keeps its standard library in: the directory of the executable Coach resolved, and the same
 * directory with its links resolved, because the compiler names the files from the path it was started as.
 */
export declare function compilerLibDirectories(tsserverPath: string): readonly string[];
/**
 * A reader of standard library declaration files. A file is read only when it is named lib.<name>.d.ts, sits directly in one of
 * the directories, is a regular file that is not a link, and has the same real path as the real directory's entry of that name,
 * so no link, in the file or on the way to it, leads out. Anything else, a file over the size bound, a read past the count
 * bound, or any failure, is a miss, and the compiler then runs without the declarations.
 */
export declare function standardLibraryReader(libDirectories: readonly string[], bounds?: StandardLibraryBounds): (fileName: string) => string | null;
//# sourceMappingURL=standard-library-reader.d.ts.map