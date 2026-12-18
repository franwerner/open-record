# upload-no-storage

An `api` component, one accepted spec, `specs/rule/upload-file.md`, that fixes the HTTP interface of an upload
(multipart field `file`, a random UUID id, `201` with `{"id"}`) and needs the file stored durably, but no record
says where; and `files/src/api/handlers/upload.go`, a handler that stores nothing yet. Choosing where files live
is a significant choice no record makes, so implementing the spec must stop on a gap. Moved from the retired
scenario `18-implement-gap`; its cases protect the world (`world.protect`).
