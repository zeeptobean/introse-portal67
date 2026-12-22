/** Record a notification refers to, or undefined when the recipient has no page for it. */
export function notificationHref(kind: string, subjectId: string): string | undefined {
  const id = encodeURIComponent(subjectId);
  switch (kind) {
    case "registration.window.opened":
    case "registration.enrollment.created":
    case "registration.enrollment.cancelled":
      return "/register";
    case "academic.grade.recorded":
    case "grades.grade.recorded":
    case "grades.grade_sheet.finalized":
      return "/grades";
    case "grades.grade_sheet.submitted":
      return "/grades/manage/" + id;
    case "grades.grade_sheet.returned":
      return "/lecturer/sections/" + id;
    case "affairs.document_request.submitted":
      return "/requests/manage?review=" + id;
    case "affairs.document_request.decided":
    case "affairs.document_request.status_changed":
      return "/requests/" + id;
  }
  if (kind.startsWith("affairs.tuition.")) return "/tuition";
}
