// The Go download client chooses the name, including the extension. A saved
// copy on the server can have a different layout or a collision suffix.
export function attachmentName(headers: Headers): string {
  const name = headers.get("X-Zlib-Filename");
  const disposition = headers.get("Content-Disposition") || "";
  const encoded =
    name || disposition.match(/;\s*filename\*=UTF-8''([^;]+)/i)?.[1];
  if (encoded) {
    try {
      return decodeURIComponent(encoded);
    } catch {
      // A gateway may rewrite an escaped filename. Keep the attachment usable.
    }
  }
  const param = disposition.match(
    /;\s*filename\s*=\s*(?:"((?:[^"\\]|\\.)*)"|([^;]+))/i,
  );
  return (
    param?.[1]?.replace(/\\(.)/g, "$1") || param?.[2]?.trim() || "download"
  );
}

type SaveWindow = Window & {
  showSaveFilePicker?: (options: {
    suggestedName: string;
  }) => Promise<FileSystemFileHandle>;
};

export async function saveToDevice(
  response: Response,
  filename: string,
  progress: (percent: number) => void,
) {
  // The Fetch body is decoded. An intermediary's compressed Content-Length
  // is not comparable to the number of bytes written to disk.
  const encoding = response.headers.get("Content-Encoding");
  const length =
    encoding && encoding !== "identity"
      ? 0
      : Number(response.headers.get("Content-Length"));
  const browser = window as SaveWindow;
  // A chooser requires transient user activation. Slow headers or an
  // unsupported browser must still go through the ordinary download manager.
  if (
    length >= 64 * 1024 * 1024 &&
    response.body &&
    typeof TransformStream !== "undefined" &&
    browser.showSaveFilePicker &&
    navigator.userActivation?.isActive
  ) {
    let file: FileSystemFileHandle | undefined;
    try {
      file = await browser.showSaveFilePicker({ suggestedName: filename });
    } catch (error) {
      if (error instanceof DOMException && error.name === "AbortError") {
        await response.body.cancel();
        return "canceled";
      }
      // Sandboxed browsers may expose the API but block the chooser.
    }
    if (file) {
      const output = await file.createWritable().catch(async () => {
        await response.body?.cancel();
        throw new Error("device_write_failed");
      });
      await track(response.body, length, progress)
        .pipeTo(output)
        .catch((error) => {
          throw new Error(
            error instanceof DOMException
              ? "device_write_failed"
              : "download_incomplete",
          );
        });
      return "saved";
    }
  }
  const source =
    response.body && length > 0 && typeof TransformStream !== "undefined"
      ? new Response(track(response.body, length, progress))
      : response;
  const blob = await source.blob().catch(() => {
    throw new Error("download_incomplete");
  });
  if (!blob.size) throw new Error("empty_download");
  if (length > 0 && blob.size !== length)
    throw new Error("download_incomplete");
  const link = document.createElement("a");
  link.href = URL.createObjectURL(blob);
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
  window.setTimeout(() => URL.revokeObjectURL(link.href), 60_000);
  return "started";
}

function track(
  stream: ReadableStream<Uint8Array>,
  length: number,
  progress: (value: number) => void,
) {
  let count = 0;
  let last = 0;
  return stream.pipeThrough(
    new TransformStream<Uint8Array, Uint8Array>({
      transform(chunk, controller) {
        count += chunk.byteLength;
        const next = Math.min(100, Math.floor((100 * count) / length));
        if (last !== next) {
          progress(next);
          last = next;
        }
        controller.enqueue(chunk);
      },
      flush() {
        if (count !== length) throw new Error("download_incomplete");
      },
    }),
  );
}
