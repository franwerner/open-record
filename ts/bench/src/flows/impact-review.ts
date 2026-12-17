// impact-review: `openrecord impact --files … --for-review --context …` as orlab, in a project of orlab's
// home holding a built fixture (options.project, relative to orlab's home). Its input is
// {files: [paths], context: text}. Relations: governs, related — the groups the command hands records over in.
import { impactReview as runImpact } from "../impact-review.ts";
import type { Answer, Flow } from "./flow.ts";

export const impactReview: Flow = {
  async run(c, _b, options) {
    if (typeof options.project !== "string") throw new Error("impact-review: options.project names the project in orlab's home");
    const files: string[] = Array.isArray(c.input.files) ? c.input.files : [String(c.input.files)];
    const { output } = await runImpact({ project: options.project, files, context: String(c.input.context) });
    const records: Answer["records"] = {};
    for (const r of output.records ?? []) records[r.path] = { relation: r.group, why: r.note };
    return { records, meta: { discarded: output.discarded ?? 0 } };
  },
};
