import type { operations } from "#lib/api";
import type { Schemas } from "../staff";
export type Audience =
  operations["announcementAudiences"]["responses"][200]["content"]["application/json"][number];
type Content = Schemas["AnnouncementContent"];
export function targetKey(a: Audience) {
  return a.audience_type + "/" + a.id;
}
export function audienceLabel(a: Audience) {
  return (
    (a.audience_type === "PROGRAM" ? "Program" : "Faculty") + " · " + a.name + " (" + a.code + ")"
  );
}
export function content(title: string, body: string, key: string, targets: Audience[]): Content {
  const text = { title: title.trim(), body_markdown: body.trim() };
  if (!text.title || !text.body_markdown) throw new Error("Enter a title and a message.");
  if (key === "GLOBAL") return { ...text, audience_type: "GLOBAL" };
  const target = targets.find((t) => targetKey(t) === key);
  if (!target) throw new Error("Choose an audience.");
  if (target.audience_type === "FACULTY")
    return { ...text, audience_type: "FACULTY", faculty_id: target.id };
  return { ...text, audience_type: "PROGRAM", program_id: target.id };
}
export function recipient(item: Content, targets: Audience[]) {
  if (item.audience_type === "GLOBAL") return "Everyone";
  const id = item.program_id ?? item.faculty_id;
  const target = targets.find((t) => t.audience_type === item.audience_type && t.id === id);
  return target ? audienceLabel(target) : item.audience_type + " · " + id;
}
