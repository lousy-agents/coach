export interface Book {
  readonly title: string;
  readonly edition: string;
}

export function parseBooks(text: string): Book[] {
  const books: unknown = JSON.parse(text);
  if (!Array.isArray(books)) throw new Error("a book list is a JSON list");
  books.forEach((book: Partial<Book> | null, index) => {
    if (typeof book?.title !== "string" || typeof book.edition !== "string" || !/^\d+\.\d+$/.test(book.edition)) {
      throw new Error(`book ${index + 1} needs a title and an edition such as 4.2`);
    };
  });
  return books as Book[];
}
