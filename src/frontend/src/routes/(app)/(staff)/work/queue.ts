import { api } from "#lib/api/client";
import { REQUEST_TYPE_LABELS } from "#lib/requests";
import { isCompleteSummary } from "../../grades/manage/grades-manager";
import { displayTime, result, type Schemas } from "../staff";
export type Petition = Schemas["CrossRegistrationPetition"];
export type Item = {
  title: string;
  type: string;
  since: string;
  href?: string;
  petition?: Petition;
};
export type Card = { label: string; value: string; hint: string; href: string };
export type Queue = { cards: Card[]; items: Item[]; warnings: string[] };

export function byAge(a: Item, b: Item) {
  return Date.parse(a.since) - Date.parse(b.since);
}
export function windowCard(rows: Schemas["RegistrationWindow"][], now = Date.now()): Card {
  const open = rows
    .filter(
      (w) => w.status === "OPEN" && Date.parse(w.opens_at) <= now && now < Date.parse(w.closes_at),
    )
    .sort((a, b) => Date.parse(a.closes_at) - Date.parse(b.closes_at));
  return {
    label: "Registration window",
    value: open.length ? open.length + " open" : "None open",
    hint: open.length ? "Closes " + displayTime(open[0].closes_at) : "View registration periods",
    href: "/windows",
  };
}
export async function getQueue(academic: boolean): Promise<Queue> {
  const items: Item[] = [],
    cards: Card[] = [],
    warnings: string[] = [];
  if (!academic) {
    const rows = result(
      await api.GET("/api/affairs/requests/queue"),
      "Could not load student requests.",
    );
    for (const r of rows)
      items.push({
        title: (r.tracking_code ?? r.id) + ", " + r.student.full_name,
        type: REQUEST_TYPE_LABELS[r.request_type_code],
        since: r.submitted_at,
        href: "/requests/manage?review=" + encodeURIComponent(r.id),
      });
    items.sort(byAge);
    cards.push(
      {
        label: "Requests to review",
        value: String(rows.length),
        hint: items.length
          ? "Oldest waiting since " + displayTime(items[0].since)
          : "Queue is clear",
        href: "/requests/manage",
      },
      {
        label: "Under review",
        value: String(rows.filter((r) => r.status === "UNDER_REVIEW").length),
        hint: "Included in requests to review",
        href: "/requests/manage",
      },
      {
        label: "Tuition records",
        value: "Look up a student",
        hint: "Check balances and payments",
        href: "/tuition/manage",
      },
    );
  } else {
    const [grades, petitions, windows, sections] = await Promise.allSettled([
      api.GET("/api/grades/sheets/submitted").then((r) => result(r, "Grade sheets unavailable")),
      api.GET("/api/registration/petitions").then((r) => result(r, "Petitions unavailable")),
      api.GET("/api/registration/windows").then((r) => result(r, "Windows unavailable")),
      api.GET("/api/academic/sections").then((r) => result(r, "Sections unavailable")),
    ]);
    if (grades.status === "fulfilled" && grades.value.every(isCompleteSummary)) {
      const rows = grades.value;
      cards.push({
        label: "Grade sheets to review",
        value: String(rows.length),
        hint: rows.length ? rows[0].course_code + " · " + rows[0].section_code : "Queue is clear",
        href: "/grades/manage",
      });
      for (const r of rows)
        items.push({
          title: r.course_code + ", " + r.section_code,
          type: "Grade sheet",
          since: r.submitted_at,
          href: "/grades/manage?review=" + encodeURIComponent(r.section_id),
        });
    } else warnings.push("Grade sheets could not be loaded.");
    if (petitions.status === "fulfilled") {
      const pending = petitions.value.filter((p) => p.status === "SUBMITTED");
      cards.push({
        label: "Cross-registration petitions",
        value: String(pending.length),
        hint: "Waiting for a decision",
        href: "#next",
      });
      const catalog = new Map(
        sections.status === "fulfilled" ? sections.value.map((s) => [s.id, s] as const) : [],
      );
      if (sections.status === "rejected" && pending.length)
        warnings.push("Course names unavailable. Section IDs are shown.");
      for (const p of pending) {
        const s = catalog.get(p.section_id);
        const section = s
          ? s.course.code + " · " + s.section_code + " · " + s.term.code
          : "Section " + p.section_id;
        items.push({
          title: section + ", student record " + p.student_id,
          type: "Cross-registration",
          since: p.submitted_at,
          petition: p,
        });
      }
    } else warnings.push("Petitions could not be loaded.");
    if (windows.status === "fulfilled") cards.push(windowCard(windows.value));
    else warnings.push("Registration periods could not be loaded.");
    items.sort(byAge);
  }
  return { cards, items, warnings };
}
