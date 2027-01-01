import { type Book, parseBooks } from "../model/book.ts";
import { bookListText } from "../stores/bookList.ts";

export async function list(path: string): Promise<Book[]> {
  return parseBooks(await bookListText(path));
}
