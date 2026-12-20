import type { RequestAttachmentInput } from "#lib/requests.js";

/** User-facing input problems detected before calling the API. */
export class InputError extends Error {}

const ALLOWED_MIME = new Set(["application/pdf", "image/jpeg", "image/png"]);
// The gateway rejects request bodies over 1 MiB; base64 adds ~33% overhead.
const MAX_TOTAL_BYTES = 900_000;

function fileToBase64(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result).split(",")[1] ?? "");
    reader.onerror = () => reject(new InputError(`Could not read "${file.name}".`));
    reader.readAsDataURL(file);
  });
}

export async function attachmentsFromFiles(files: File[]): Promise<RequestAttachmentInput[]> {
  const inputs: RequestAttachmentInput[] = [];
  let total = 0;

  for (const file of files) {
    if (!ALLOWED_MIME.has(file.type)) {
      throw new InputError(`"${file.name}": only PDF, JPEG and PNG files are accepted.`);
    }
    total += file.size;
    if (total > MAX_TOTAL_BYTES) {
      throw new InputError("Attachments are too large; submit fewer or smaller files.");
    }
    inputs.push({
      original_name: file.name.slice(0, 255),
      mime_type: file.type as RequestAttachmentInput["mime_type"],
      content_base64: await fileToBase64(file),
    });
  }
  return inputs;
}
