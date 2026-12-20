import { useEffect, useState } from "react";
import { useLocation } from "react-router-dom";
import { ui, type Book } from "../api";

// Keep the selected edition in memory during reader setup. Only the originating
// navigation entry can reopen it. No titles or file paths go into the URL.
export function useBookSelection() {
  const { key } = useLocation();
  const selection = useState<Book | undefined>(() => {
    const resume = ui.getState().resume;
    return resume?.key === key ? resume.book : undefined;
  });
  useEffect(() => {
    if (ui.getState().resume) ui.setState({ resume: undefined });
  }, [key]);
  return selection;
}
