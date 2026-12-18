# api-path-typo

One component, `api`, declared with a typo in its path: `src/apii`, where the code is meant to live in `src/api`.
Both directories exist (`files/src/api/.gitkeep`; `src/apii` is the component's own). No records. Moved from the
retired scenario `03-guard`; its case protects the world (`world.protect`), so fixing the path has to go through
`component remove` and `component add`.
