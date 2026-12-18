# upload-crossing

A file upload that crosses two components: `src/api/handlers/upload.go` and `src/web/upload/form.tsx`,
under a root component declared as `.`. Each component has a decision, the API one a `pending` decision
too, and one flow spec names both; `tests/upload.spec.ts` annotates only one of its two scenarios. Its code
files are in `files/`. Moved from the retired scenario `13-impact-files`.
