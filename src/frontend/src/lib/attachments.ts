import type { RequestAttachmentInput } from "#lib/requests.js";

/** User-facing input problems detected before calling the API. */
export class InputError extends Error {}

const ALLOWED_MIME = new Set(["application/pdf", "image/jpeg", "image/png"]);
// Match the document service limits for an evidence revision.
const MAX_TOTAL_BYTES = 15 * 1024 * 1024;

function fileToBase64(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => {
      if (typeof reader.result === "string") resolve(reader.result.split(",")[1] ?? "");
      else reject(new InputError("Could not read the selected file."));
    };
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
    if (!file.size || file.size > 5 * 1024 * 1024)
      throw new InputError("Each attachment must be nonempty and at most 5 MiB.");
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
