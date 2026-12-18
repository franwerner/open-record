# arch-linter

One component, `api`, and two accepted decisions: the layering rule, `decisions/api/structure/layers.md` (the
domain never imports infrastructure), and the tool that enforces it, `decisions/api/delivery/arch-linter.md`
(go-arch-lint), with its configuration file `files/.go-arch-lint.yml`. No checks yet. Moved from the retired
scenario `09-checks`: a check registered for go-arch-lint is justified by the tool decision and enforces the
layering one.
