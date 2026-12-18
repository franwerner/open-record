/* @ds-bundle: {"format":4,"namespace":"openrecord","components":[{"name":"Logo"},{"name":"Pointer"},{"name":"Seal"},{"name":"Icon"},{"name":"Button"},{"name":"Input"},{"name":"Select"},{"name":"ToggleGroup"},{"name":"Tabs"},{"name":"CommandPalette"},{"name":"StatusBadge"},{"name":"StatusDot"},{"name":"Pill"},{"name":"ModelChip"},{"name":"Delta"},{"name":"StatCard"},{"name":"Sparkline"},{"name":"RunStrip"},{"name":"PassBar"},{"name":"CheckGrid"},{"name":"CaseRow"},{"name":"PassChart"},{"name":"Scatter"},{"name":"CaseField"},{"name":"Tooltip"},{"name":"Sheet"},{"name":"Toast"},{"name":"WarningBand"},{"name":"CodeBlock"},{"name":"InlineDiff"},{"name":"AgentTimeline"},{"name":"ChatBubble"},{"name":"EmptyState"},{"name":"ParticleField"},{"name":"CaseCard"},{"name":"Constellation"},{"name":"RunTimeline"},{"name":"CheckMatrix"},{"name":"WorkflowDiagram"},{"name":"PersonCard"}]} */
// openrecord's design system: the components Claude Design generated (evals/ui/design/), as an ES module.
// Kept as written there, so a new export of the design replaces this file the same way.
import React from 'react'

  var h = React.createElement;
  var F = React.Fragment;

  function cx() {
    var out = [];
    for (var i = 0; i < arguments.length; i++) if (arguments[i]) out.push(arguments[i]);
    return out.join(' ');
  }

  /* ---------- geometry of the mark (28-unit grid) ---------- */
  var DROP = 'M4 4 L18 7.5 C24 9 25.5 16 21 20.5 C16.5 25 9.5 23.5 8 17.5 Z';
  var R = 'M12 11H16V12.6H13.6V17H12Z';
  var SEAL = 'M16.4 15.4H18.2V17.2H16.4Z';

  /* ---------- statuses ---------- */
  var STATUS = {
    passing: { key: 'passed', word: 'passing', shape: 'dot' },
    passed: { key: 'passed', word: 'passed', shape: 'dot' },
    failing: { key: 'failed', word: 'failing', shape: 'square' },
    failed: { key: 'failed', word: 'failed', shape: 'square' },
    unstable: { key: 'unstable', word: 'unstable', shape: 'half' },
    warning: { key: 'unstable', word: 'warning', shape: 'half' },
    unknown: { key: 'unknown', word: 'unknown', shape: 'ring' },
    running: { key: 'running', word: 'running', shape: 'pulse' },
    skipped: { key: 'skipped', word: 'skipped', shape: 'dash' },
    'never-ran': { key: 'skipped', word: 'never ran', shape: 'dash' },
    'not-reached': { key: 'skipped', word: 'not reached', shape: 'dash' }
  };
  function st(s) { return STATUS[s] || STATUS.unknown; }

  /* ---------- Icon ---------- */
  var ICONS = {
    play: 'M7 5l11 7-11 7z',
    pencil: 'M4 20h4L19 9l-4-4L4 16zM14 6l4 4',
    gavel: 'M13 4l7 7M10 7l7 7M11.5 5.5l-6 6 3 3 6-6M8 13l-5 5M4 21h9',
    braces: 'M9 4c-2 0-3 1-3 3v2c0 1-1 2-2 2v2c1 0 2 1 2 2v2c0 2 1 3 3 3M15 4c2 0 3 1 3 3v2c0 1 1 2 2 2v2c-1 0-2 1-2 2v2c0 2-1 3-3 3',
    search: 'M11 18a7 7 0 1 0 0-14 7 7 0 0 0 0 14zM20 20l-4-4',
    x: 'M6 6l12 12M18 6L6 18',
    chevronRight: 'M9 5l7 7-7 7',
    chevronDown: 'M5 9l7 7 7-7',
    terminal: 'M4 6l6 6-6 6M12 18h8',
    file: 'M6 3h8l4 4v14H6zM14 3v4h4',
    check: 'M5 12l5 5 9-10',
    alert: 'M12 4l9 16H3zM12 10v4M12 17v.5',
    stop: 'M7 7h10v10H7z',
    command: 'M9 6a3 3 0 1 0-3 3h12a3 3 0 1 0-3-3v12a3 3 0 1 0 3-3H6a3 3 0 1 0 3 3z',
    filter: 'M4 5h16l-6 8v6l-4-2v-4z',
    link: 'M10 14a4 4 0 0 0 6 0l3-3a4 4 0 0 0-6-6l-1 1M14 10a4 4 0 0 0-6 0l-3 3a4 4 0 0 0 6 6l1-1',
    message: 'M4 5h16v11H9l-5 4z',
    chat: 'M3 4h12v8H7l-4 3zM9 15v1h8l4 3V8h-3',
    store: 'M4 6c0-1.7 3.6-3 8-3s8 1.3 8 3-3.6 3-8 3-8-1.3-8-3zM4 6v12c0 1.7 3.6 3 8 3s8-1.3 8-3V6M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3',
    flag: 'M5 21V4h11l-2 4 2 4H5'
  };
  function Icon(p) {
    var size = p.size || 16;
    return h('svg', {
      className: cx('or-icon', p.className), width: size, height: size, viewBox: '0 0 24 24', fill: 'none',
      stroke: 'currentColor', strokeWidth: p.strokeWidth || 1.75, strokeLinecap: 'round', strokeLinejoin: 'round',
      'aria-hidden': p.label ? undefined : 'true', role: p.label ? 'img' : undefined, 'aria-label': p.label
    }, h('path', { d: ICONS[p.name] || ICONS.x }));
  }

  /* ---------- Logo ---------- */
  function MarkSvg(p) {
    var size = p.size || 28;
    return h('svg', { className: 'or-mark', width: size, height: size * 22 / 23, viewBox: '3 3 23 22', role: 'img', 'aria-label': p.label || 'openrecord' },
      h('path', { d: DROP, className: 'or-logo-drop' }),
      h('path', { d: R, className: 'or-logo-r' }),
      h('path', { d: SEAL, className: 'or-logo-seal' }));
  }
  function Logo(p) {
    var variant = p.variant || 'lockup';
    var size = p.size || 28;
    if (variant === 'mark') return h(MarkSvg, { size: size });
    var stacked = variant === 'stacked';
    return h('span', { className: cx('or-logo', stacked && 'or-logo-stacked'), style: { '--or-logo-size': size + 'px' } },
      h(MarkSvg, { size: stacked ? size * 1.7 : size, label: '' }),
      h('span', { className: 'or-wordmark', 'aria-hidden': 'true' }, 'openrecord'),
      h('span', { className: 'or-sr' }, 'openrecord'));
  }

  /* ---------- Pointer (the agent cursor, the mascot) ---------- */
  var TONES = ['tinta', 'niebla', 'salvia', 'marea', 'arena', 'lavanda', 'vino', 'musgo'];
  function PointerGlyph(tone, extra) {
    return h('g', extra || null,
      h('path', { d: DROP, fill: 'var(--agent-' + tone + ')', stroke: 'var(--on-agent)', strokeWidth: 1.2, strokeLinejoin: 'round' }),
      h('path', { d: R, fill: 'var(--on-agent)' }),
      h('path', { d: SEAL, fill: 'var(--on-agent)' }));
  }
  function Pointer(p) {
    var tone = TONES.indexOf(p.tone) >= 0 ? p.tone : 'salvia';
    var state = p.state || 'idle';
    var size = p.size || 28;
    var label = p.name ? p.name + (p.label ? ' · ' + p.label : '') : p.label;
    var aria = (p.name || 'agente') + ' · ' + ({ idle: 'quieto', reading: 'leyendo', working: 'trabajando', 'needs-you': 'te necesita', stuck: 'trabado' }[state] || state);
    var svg;
    var big = state === 'working' || state === 'needs-you' || state === 'stuck';
    if (!big) {
      svg = h('svg', { width: size, height: size, viewBox: '0 0 28 28', style: { overflow: 'visible' }, className: cx('or-pointer-svg', state === 'idle' && 'or-breathe'), role: 'img', 'aria-label': aria },
        state === 'reading' ? h('g', { className: 'or-reading' },
          h('circle', { cx: 9, cy: -2, r: 1.6, fill: 'var(--agent-' + tone + ')' }),
          h('circle', { cx: 14, cy: -2, r: 1.6, fill: 'var(--agent-' + tone + ')' }),
          h('circle', { cx: 19, cy: -2, r: 1.6, fill: 'var(--agent-' + tone + ')' })) : null,
        PointerGlyph(tone));
    } else {
      var px = size * 52 / 28;
      var prog = Math.max(0, Math.min(1, p.progress == null ? 0.3 : p.progress));
      var circ = 2 * Math.PI * 21;
      svg = h('svg', { width: px, height: px, viewBox: '-12 -12 52 52', className: 'or-pointer-svg', role: 'img', 'aria-label': aria, style: { margin: -(px - size) / 2 + 'px' } },
        state === 'working' ? h(F, null,
          h('circle', { cx: 14, cy: 14, r: 21, fill: 'none', stroke: 'var(--agent-' + tone + ')', strokeOpacity: 0.2, strokeWidth: 2.5 }),
          h('circle', { cx: 14, cy: 14, r: 21, fill: 'none', stroke: 'var(--agent-' + tone + ')', strokeWidth: 2.5, strokeLinecap: 'round', strokeDasharray: (circ * prog) + ' ' + circ, transform: 'rotate(-90 14 14)', className: 'or-arc' })) : null,
        state === 'stuck' ? h('circle', { cx: 14, cy: 15, r: 21, fill: 'none', stroke: 'var(--status-failed)', strokeWidth: 2 }) : null,
        PointerGlyph(tone, state === 'stuck' ? { transform: 'rotate(16 14 14)' } : null),
        state === 'needs-you' ? h(F, null,
          h('circle', { cx: 28, cy: 0, r: 8, fill: 'var(--ink)' }),
          h('text', { x: 28, y: 4, textAnchor: 'middle', fontFamily: 'IBM Plex Sans, sans-serif', fontSize: 11, fontWeight: 600, fill: 'var(--on-ink)' }, '?')) : null);
    }
    return h('span', { className: 'or-pointer' }, svg,
      label ? h('span', { className: 'or-pointer-label', style: { background: 'var(--agent-' + tone + ')' } }, label) : null);
  }

  /* ---------- Seal (settled) ---------- */
  function Seal(p) {
    var size = p.size || 8;
    return h('span', { className: 'or-seal-mark', title: p.label === false ? undefined : 'settled' },
      h('span', { className: 'or-seal-square', style: { width: size, height: size }, 'aria-hidden': 'true' }),
      p.label === false ? h('span', { className: 'or-sr' }, 'settled') : h('span', null, p.label || 'settled'));
  }

  /* ---------- Button ---------- */
  function Kbd(p) { return h('kbd', { className: 'or-kbd' }, p.children); }
  function Button(p) {
    var variant = p.variant || 'secondary';
    var rest = {};
    for (var k in p) if (['variant', 'size', 'icon', 'kbd', 'pill', 'className', 'children'].indexOf(k) < 0) rest[k] = p[k];
    rest.className = cx('or-btn', 'or-btn-' + variant, 'or-btn-' + (p.size || 'md'), p.pill && 'or-btn-pill', !p.children && 'or-btn-icon-only', p.className);
    rest.type = p.type || 'button';
    return h('button', rest,
      p.icon ? h(Icon, { name: p.icon, size: p.size === 'lg' ? 18 : 16 }) : null,
      p.children ? h('span', null, p.children) : null,
      p.kbd ? h(Kbd, null, p.kbd) : null);
  }

  /* ---------- Input / Select ---------- */
  var uid = 0;
  function useId(given) { var r = React.useRef(given || ('or-f' + (++uid))); return r.current; }
  function Field(p, control, id) {
    return h('div', { className: cx('or-field', p.error && 'or-field-error') },
      p.label ? h('label', { className: 'or-field-label', htmlFor: id }, p.label) : null,
      control,
      p.error ? h('span', { className: 'or-field-msg', id: id + '-msg' }, h(Icon, { name: 'alert', size: 14 }), p.error)
        : p.hint ? h('span', { className: 'or-field-hint', id: id + '-msg' }, p.hint) : null);
  }
  function Input(p) {
    var id = useId(p.id);
    var input = h('input', {
      id: id, className: cx('or-input', p.mono && 'or-mono-input'), placeholder: p.placeholder, defaultValue: p.defaultValue, value: p.value,
      onChange: p.onChange, readOnly: p.value != null && !p.onChange, disabled: p.disabled, type: p.type || 'text',
      'aria-invalid': p.error ? 'true' : undefined, 'aria-describedby': (p.error || p.hint) ? id + '-msg' : undefined
    });
    var control = p.icon || p.kbd ? h('div', { className: 'or-input-wrap' },
      p.icon ? h(Icon, { name: p.icon, size: 16, className: 'or-input-icon' }) : null, input,
      p.kbd ? h(Kbd, null, p.kbd) : null) : input;
    return Field(p, control, id);
  }
  function Select(p) {
    var id = useId(p.id);
    var control = h('div', { className: 'or-select-wrap' },
      h('select', { id: id, className: cx('or-input', 'or-select', p.mono && 'or-mono-input'), defaultValue: p.defaultValue, value: p.value, onChange: p.onChange || function () {}, disabled: p.disabled },
        (p.options || []).map(function (o) { var v = typeof o === 'string' ? o : o.value; return h('option', { key: v, value: v }, typeof o === 'string' ? o : o.label); })),
      h(Icon, { name: 'chevronDown', size: 14, className: 'or-select-chev' }));
    return Field(p, control, id);
  }

  /* ---------- ToggleGroup / Tabs ---------- */
  function ToggleGroup(p) {
    var s = React.useState(p.defaultValue || (p.options[0] && (p.options[0].value || p.options[0])));
    var value = p.value != null ? p.value : s[0];
    return h('div', { className: 'or-toggle', role: 'radiogroup', 'aria-label': p.label },
      p.options.map(function (o) {
        var v = typeof o === 'string' ? o : o.value, l = typeof o === 'string' ? o : o.label;
        var on = v === value;
        return h('button', { key: v, type: 'button', role: 'radio', 'aria-checked': on, className: cx('or-toggle-item', on && 'is-on'),
          onClick: function () { s[1](v); p.onChange && p.onChange(v); } },
          l, o.count != null ? h('span', { className: 'or-count' }, o.count) : null);
      }));
  }
  function Tabs(p) {
    var s = React.useState(p.defaultValue || p.tabs[0].id);
    var value = p.value != null ? p.value : s[0];
    return h('div', { className: 'or-tabs', role: 'tablist', 'aria-label': p.label },
      p.tabs.map(function (t) {
        var on = t.id === value;
        return h('button', { key: t.id, type: 'button', role: 'tab', 'aria-selected': on, className: cx('or-tab', on && 'is-on'),
          onClick: function () { s[1](t.id); p.onChange && p.onChange(t.id); } },
          t.label, t.count != null ? h('span', { className: 'or-count' }, t.count) : null);
      }));
  }

  /* ---------- CommandPalette ---------- */
  function CommandPalette(p) {
    var groups = [];
    (p.items || []).forEach(function (it) {
      var g = groups.filter(function (x) { return x.name === it.group; })[0];
      if (!g) { g = { name: it.group, items: [] }; groups.push(g); }
      g.items.push(it);
    });
    var n = -1;
    return h('div', { className: 'or-cmdk', role: 'dialog', 'aria-label': 'Command palette' },
      h('div', { className: 'or-cmdk-search' }, h(Icon, { name: 'search', size: 16 }),
        h('input', { className: 'or-cmdk-input', defaultValue: p.query, placeholder: 'Type a command or search…', 'aria-label': 'Search commands' }),
        h(Kbd, null, 'esc')),
      h('div', { className: 'or-cmdk-list', role: 'listbox' },
        groups.map(function (g) {
          return h('div', { key: g.name, className: 'or-cmdk-group' },
            h('div', { className: 'or-cmdk-group-label' }, g.name),
            g.items.map(function (it) {
              n++;
              var on = n === (p.active || 0);
              return h('div', { key: it.label, role: 'option', 'aria-selected': on, className: cx('or-cmdk-item', on && 'is-on') },
                it.icon ? h(Icon, { name: it.icon, size: 16 }) : null,
                h('span', { className: cx('or-cmdk-label', it.mono && 'or-mono') }, it.label),
                it.hint ? h('span', { className: 'or-cmdk-hint' }, it.hint) : null,
                it.kbd ? h(Kbd, null, it.kbd) : null);
            }));
        })),
      h('div', { className: 'or-cmdk-foot' }, h('span', null, h(Kbd, null, '↑↓'), ' move'), h('span', null, h(Kbd, null, '↵'), ' open'), h('span', null, h(Kbd, null, '⌘K'), ' toggle')));
  }

  /* ---------- Status ---------- */
  function StatusDot(p) {
    var s = st(p.status);
    var size = p.size || 8;
    return h('span', { className: cx('or-dot', 'or-dot-' + s.shape), style: { '--or-c': 'var(--status-' + s.key + ')', width: size, height: size }, 'aria-hidden': p.label ? undefined : 'true', role: p.label ? 'img' : undefined, 'aria-label': p.label ? s.word : undefined });
  }
  function StatusBadge(p) {
    var s = st(p.status);
    return h('span', { className: cx('or-badge', p.quiet && 'or-badge-quiet'), style: { '--or-c': 'var(--status-' + s.key + ')', '--or-bg': 'var(--status-' + s.key + '-soft)' } },
      h(StatusDot, { status: p.status }), h('span', null, p.label || s.word));
  }

  /* ---------- Pill / ModelChip / Delta ---------- */
  function Pill(p) {
    return h('span', { className: cx('or-pill', 'or-pill-' + (p.tone || 'neutral'), p.mono !== false && 'or-mono'), title: p.title }, p.icon ? h(Icon, { name: p.icon, size: 12 }) : null, p.children);
  }
  function ModelChip(p) {
    var unknown = !p.effort;
    return h(Pill, { tone: unknown ? 'warning' : 'neutral', title: unknown ? 'Effort was not recorded for this run' : undefined },
      p.model + ' · ', unknown ? h('span', null, 'effort ?') : p.effort);
  }
  function Delta(p) {
    var v = p.value;
    if (v == null || v === 0) return h('span', { className: 'or-delta or-delta-flat' }, p.flatLabel || '±0');
    var better = (p.better || 'up') === 'up' ? v > 0 : v < 0;
    var txt = p.format ? p.format(v) : ((v > 0 ? '+' : '−') + Math.abs(v) + (p.unit || ''));
    return h('span', { className: cx('or-delta', better ? 'or-delta-good' : 'or-delta-bad') },
      h('span', { 'aria-hidden': 'true' }, v > 0 ? '▲' : '▼'), txt,
      h('span', { className: 'or-sr' }, better ? ' better' : ' worse'));
  }

  /* ---------- Sparkline ---------- */
  function Sparkline(p) {
    var d = p.data || [], w = p.width || 96, ht = p.height || 24;
    var max = Math.max.apply(null, d.concat([p.max || 0])), min = p.bars ? 0 : Math.min.apply(null, d);
    var span = max - min || 1;
    var color = p.color || 'var(--ink-muted)';
    if (p.bars) {
      var bw = w / d.length;
      return h('svg', { width: w, height: ht, viewBox: '0 0 ' + w + ' ' + ht, className: 'or-spark', 'aria-hidden': 'true' },
        d.map(function (v, i) { var bh = Math.max(1, (v - min) / span * ht); return h('rect', { key: i, x: i * bw + 1, y: ht - bh, width: bw - 2, height: bh, rx: 1, fill: i === d.length - 1 ? 'var(--ink)' : color }); }));
    }
    var pts = d.map(function (v, i) { return [(d.length === 1 ? w / 2 : i / (d.length - 1) * (w - 4) + 2), ht - 2 - (v - min) / span * (ht - 4)]; });
    var last = pts[pts.length - 1];
    return h('svg', { width: w, height: ht, viewBox: '0 0 ' + w + ' ' + ht, className: 'or-spark', 'aria-hidden': 'true' },
      h('polyline', { points: pts.map(function (q) { return q.join(','); }).join(' '), fill: 'none', stroke: color, strokeWidth: 1.5, strokeLinejoin: 'round', strokeLinecap: 'round' }),
      last ? h('circle', { cx: last[0], cy: last[1], r: 2.5, fill: 'var(--ink)' }) : null);
  }

  /* ---------- StatCard ---------- */
  function StatCard(p) {
    var s = p.status ? st(p.status) : null;
    var Tag = p.onClick || p.asButton ? 'button' : 'div';
    return h(Tag, { className: cx('or-stat', p.bare && 'or-stat-bare', p.selected && 'is-on'), type: Tag === 'button' ? 'button' : undefined, onClick: p.onClick, 'aria-pressed': Tag === 'button' ? !!p.selected : undefined },
      h('span', { className: 'or-stat-label' }, s ? h(StatusDot, { status: p.status }) : null, p.label),
      h('span', { className: 'or-stat-row' },
        h('span', { className: 'or-stat-value', style: s ? { color: 'var(--status-' + s.key + ')' } : null }, h(CountUp, { value: p.value })),
        p.delta != null ? h(Delta, { value: p.delta, better: p.better, unit: p.unit, format: p.format }) : null),
      p.spark ? h('span', { className: 'or-stat-spark' }, h(Sparkline, { data: p.spark, bars: p.bars, width: 140, height: 28 })) : null,
      p.note ? h('span', { className: 'or-stat-note' }, p.note) : null);
  }

  function CountUp(p) { return h(F, null, useCountUp(p.value)); }

  /* ---------- RunStrip ---------- */
  function RunStrip(p) {
    var runs = p.runs || [], max = p.max || 10;
    var pad = Math.max(0, max - runs.length);
    var cells = [];
    for (var i = 0; i < pad; i++) cells.push(h('span', { key: 'e' + i, className: 'or-cell or-cell-empty', style: { '--i': i } }));
    runs.forEach(function (r, i) {
      var s = st(r);
      cells.push(h('span', { key: i, className: cx('or-cell', 'or-cell-pop', 'or-cell-' + s.key, i === runs.length - 1 && 'or-cell-last'), title: s.word, style: { '--i': pad + i } }));
    });
    return h('span', { className: 'or-runstrip', role: 'img', 'aria-label': 'Last ' + runs.length + ' runs: ' + runs.map(function (r) { return st(r).word; }).join(', ') }, cells);
  }

  /* ---------- PassBar ---------- */
  function PassBar(p) {
    var frac = p.total ? p.passed / p.total : 0;
    var tick = p.powk;
    return h('span', { className: 'or-passbar' },
      h('span', { className: 'or-passbar-track', role: 'img', 'aria-label': p.passed + ' of ' + p.total + ' trials passed' + (tick != null ? ', pass^k ' + Math.round(tick * 100) + '%' : '') },
        h('span', { className: 'or-passbar-fill', style: { width: frac * 100 + '%', background: frac === 1 ? 'var(--status-passed)' : frac === 0 ? 'var(--status-failed)' : 'var(--status-unstable)' } }),
        tick != null ? h('span', { className: 'or-passbar-tick', style: { left: tick * 100 + '%' } }) : null),
      h('span', { className: 'or-mono-num or-passbar-num' }, p.passed + '/' + p.total),
      p.delta != null ? h(Delta, { value: p.delta }) : null);
  }

  /* ---------- CheckGrid (trials × checks) ---------- */
  function KindMark(kind) {
    return h('span', { className: 'or-kind', title: kind === 'judge' ? 'decided by the LLM judge' : 'decided by code' },
      h(Icon, { name: kind === 'judge' ? 'gavel' : 'braces', size: 12 }),
      h('span', { className: 'or-sr' }, kind === 'judge' ? 'judge' : 'code'));
  }
  function CheckGrid(p) {
    var trials = p.trials || [];
    var cols = 'minmax(0,1fr) 28px 44px ' + trials.map(function () { return '18px'; }).join(' ') + ' 52px';
    var rows = [];
    rows.push(h('div', { key: 'hd', className: 'or-grid-row or-grid-head', style: { gridTemplateColumns: cols } },
      h('span', null, 'check'), h('span', null), h('span', null, 'weight'),
      trials.map(function (t, i) { return h('span', { key: i, className: 'or-grid-trial', title: t.reached ? 'reached ' + t.reached : t.invalid }, 'T' + (i + 1)); }),
      h('span', { style: { textAlign: 'right' } }, 'passed')));
    (p.steps || []).forEach(function (step) {
      rows.push(h('div', { key: 's' + step.name, className: 'or-grid-step' }, step.name));
      step.checks.forEach(function (c) {
        var passed = c.cells.filter(function (x) { return x === 'passed'; }).length;
        var counted = c.cells.filter(function (x, i) { return !(trials[i] && trials[i].invalid); }).length;
        rows.push(h('div', { key: c.key, className: cx('or-grid-row', c.weight === 'score' && 'or-grid-score', c.selected && 'is-on'), style: { gridTemplateColumns: cols } },
          h('span', { className: 'or-grid-check' }, h('span', { className: 'or-mono' }, c.key), h('span', { className: 'or-grid-what' }, c.label)),
          KindMark(c.kind),
          h('span', { className: 'or-mono-xs or-grid-weight' }, c.weight || 'must'),
          c.cells.map(function (x, i) {
            var inv = trials[i] && trials[i].invalid;
            var s = st(x);
            return h('span', { key: i, className: cx('or-cell', 'or-cell-lg', inv ? 'or-cell-invalid' : x === 'not-reached' ? 'or-cell-hatch' : 'or-cell-' + s.key), title: inv ? 'invalid trial: ' + inv : s.word, role: 'img', 'aria-label': 'T' + (i + 1) + ' ' + (inv ? 'invalid' : s.word) });
          }),
          h('span', { className: 'or-mono-xs or-grid-margin' }, passed + ' of ' + counted)));
      });
    });
    return h('div', { className: 'or-grid' }, rows,
      h('div', { className: 'or-grid-foot' }, trials.map(function (t, i) {
        return h('span', { key: i, className: 'or-mono-xs' }, 'T' + (i + 1) + ' · ' + (t.invalid ? 'invalid: ' + t.invalid : 'reached ' + t.reached));
      })));
  }

  /* ---------- CaseRow ---------- */
  function CaseRow(p) {
    var c = p.case || p;
    return h('div', { className: cx('or-caserow', c.regressed && 'is-regressed', p.selected && 'is-on'), role: 'row', tabIndex: 0 },
      h('span', { role: 'cell', className: 'or-caserow-status' }, h(StatusBadge, { status: c.status, quiet: true })),
      h('span', { role: 'cell', className: 'or-caserow-name' }, h('span', { className: 'or-mono' }, c.name), h('span', { className: 'or-caserow-desc' }, c.description)),
      h('span', { role: 'cell' }, h(RunStrip, { runs: c.runs, max: 10 })),
      h('span', { role: 'cell' }, c.total ? h(PassBar, { passed: c.passed, total: c.total, powk: c.powk, delta: c.passDelta }) : h('span', { className: 'or-mono-xs or-faint' }, '—')),
      h('span', { role: 'cell' }, c.model ? h(ModelChip, { model: c.model, effort: c.effort }) : null),
      h('span', { role: 'cell', className: 'or-caserow-cost' }, c.cost != null ? h(F, null, h('span', { className: 'or-mono-num' }, '$' + c.cost.toFixed(2)), c.costDelta != null ? h(Delta, { value: c.costDelta, better: 'down', format: function (v) { return (v > 0 ? '+' : '−') + '$' + Math.abs(v).toFixed(2); } }) : null) : h('span', { className: 'or-mono-xs or-faint' }, '—')),
      h('span', { role: 'cell', className: 'or-mono-xs or-caserow-when', title: c.version }, c.when || '—'));
  }


  /* ---------- CaseCard (exceptions first) ---------- */
  function CaseCard(p) {
    var c = p.case || {};
    var s = st(c.status);
    var big = p.size === 'l';
    var never = c.status === 'never-ran';
    return h('article', { className: cx('or-ccard', big && 'or-ccard-l', never && 'or-ccard-never', p.selected && 'is-on'), tabIndex: 0, style: { '--or-c': 'var(--status-' + s.key + ')' } },
      h('div', { className: 'or-ccard-top' },
        h('span', { className: 'or-ccard-word' }, h(StatusDot, { status: c.status, size: big ? 10 : 8 }), s.word),
        c.regressed ? h(Pill, { tone: 'neutral' }, 'regressed') : null,
        h('span', { style: { flex: 1 } }),
        c.model ? h(ModelChip, { model: c.model, effort: c.effort }) : null),
      h('div', { className: 'or-ccard-name' },
        h('span', { className: 'or-ccard-role' }, (c.name || '').split('/')[0]),
        h('span', { className: 'or-ccard-id' }, (c.name || '').split('/').slice(1).join('/') || c.name)),
      c.reason ? h('p', { className: 'or-ccard-why' }, c.reason) : h('p', { className: 'or-ccard-desc' }, c.description),
      h('div', { className: 'or-ccard-foot' },
        never ? h(Button, { variant: 'secondary', size: 'sm', pill: true, icon: 'play' }, 'Run first time')
          : h(F, null,
            h(RunStrip, { runs: c.runs, max: big ? 10 : 6 }),
            c.total ? h(PassBar, { passed: c.passed, total: c.total, powk: c.powk }) : null,
            h('span', { style: { flex: 1 } }),
            c.cost != null ? h('span', { className: 'or-mono-num', style: { fontSize: 12 } }, '$' + c.cost.toFixed(2)) : null,
            c.costDelta != null ? h(Delta, { value: c.costDelta, better: 'down', format: function (v) { return (v > 0 ? '+' : '−') + '$' + Math.abs(v).toFixed(2); } }) : null)));
  }

  /* ---------- Constellation (what is fine, quietly) ---------- */
  function Constellation(p) {
    var groups = p.groups || [];
    return h('div', { className: 'or-const' }, groups.map(function (g, gi) {
      return h('div', { key: g.role, className: 'or-const-group' },
        h('span', { className: 'or-const-label' }, h('span', { className: 'or-mono-sm' }, g.role), h('span', { className: 'or-mono-xs or-faint' }, g.cases.length + (p.word ? ' ' + p.word : ''))),
        h('div', { className: 'or-const-field' }, g.cases.map(function (c, i) {
          var k = gi * 7 + i;
          var dy = ((k * 37) % 23) - 11, dx = ((k * 53) % 9) - 4;
          var s = st(c.status || 'passing');
          return h('button', { key: c.name, type: 'button', className: 'or-const-dot', 'data-name': c.name, 'aria-label': c.name + ' · ' + s.word,
            style: { '--or-c': 'var(--status-' + s.key + ')', '--i': k, transform: 'translate(' + dx + 'px,' + dy + 'px)' } });
        })));
    }));
  }


  /* ---------- RunTimeline (runs on a line, not a list) ---------- */
  function RunTimeline(p) {
    var runs = p.runs || [], sel = p.selected || [];
    return h('div', { className: 'or-rtl', role: 'listbox', 'aria-label': 'Runs', 'aria-multiselectable': 'true' },
      h('span', { className: 'or-rtl-axis', 'aria-hidden': 'true' }),
      runs.map(function (r, i) {
        var s = st(r.status), on = sel.indexOf(i) >= 0;
        return h('button', { key: i, type: 'button', role: 'option', 'aria-selected': on, className: cx('or-rtl-run', on && 'is-on', r.kept && 'is-kept'), style: { '--or-c': 'var(--status-' + s.key + ')', '--i': i }, title: r.date + ' · ' + s.word + (r.kept ? ' · kept only' : '') },
          r.tag ? h('span', { className: 'or-rtl-tag' }, r.tag) : null,
          h('span', { className: 'or-rtl-bar' }, h('span', { className: 'or-rtl-fill', style: { height: Math.max(6, r.powk * 100) + '%' } })),
          h('span', { className: 'or-rtl-dot' }),
          h('span', { className: 'or-rtl-date' }, r.date),
          h('span', { className: 'or-rtl-meta' }, 'pass@k ' + Math.round(r.powk * 100) + '%'),
          h('span', { className: cx('or-rtl-model', !r.effort && 'is-unknown') }, (r.model || '').replace('-5-5', '') + ' · ' + (r.effort || '?')));
      }));
  }

  /* ---------- CheckMatrix (trials × checks as lights) ---------- */
  function CheckMatrix(p) {
    var steps = p.steps || [], rows = p.rows || [], hi = p.highlight || [], sel = p.selected;
    var cols = [];
    steps.forEach(function (s, si) { s.checks.forEach(function (c, ci) { cols.push({ step: s.name, si: si, first: ci === 0, c: c }); }); });
    return h('div', { className: 'or-mx', role: 'grid', 'aria-label': p.label || 'Trials by checks' },
      h('div', { className: 'or-mx-row or-mx-steps', role: 'row' }, h('span', { className: 'or-mx-lab' }),
        cols.map(function (k, i) { return h('span', { key: i, className: cx('or-mx-step', k.first && 'is-first'), role: 'columnheader' }, k.first ? k.step : ''); })),
      rows.map(function (r, ri) {
        return h('div', { key: ri, className: cx('or-mx-row', r.invalid && 'is-invalid', r.divider && 'has-divider'), role: 'row' },
          h('span', { className: 'or-mx-lab', role: 'rowheader' }, h('span', { className: 'or-mono-sm' }, r.label), r.sub ? h('span', { className: 'or-mono-xs or-faint' }, r.sub) : null),
          cols.map(function (k, ci) {
            var v = r.cells[ci], s = st(v);
            var cls = cx('or-light', 'or-light-' + (v === 'not-reached' ? 'off' : s.key), k.c.weight === 'score' && 'is-score', hi.indexOf(ci) >= 0 && 'is-hi', sel === ci && 'is-sel', k.first && 'is-first');
            return h('button', { key: ci, type: 'button', role: 'gridcell', className: cls, 'data-name': k.c.key + ' · ' + (v === 'not-reached' ? 'not reached' : s.word), 'aria-label': r.label + ' · ' + k.c.key + ' · ' + s.word, style: { '--i': ri * cols.length + ci } });
          }));
      }),
      h('div', { className: 'or-mx-row or-mx-keys', 'aria-hidden': 'true' }, h('span', { className: 'or-mx-lab' }),
        cols.map(function (k, i) { return h('span', { key: i, className: cx('or-mx-key', sel === i && 'is-sel', k.first && 'is-first') }, h(Icon, { name: k.c.kind === 'judge' ? 'gavel' : 'braces', size: 10 })); })));
  }


  /* ---------- WorkflowDiagram (what a case does, step by step) ---------- */
  function WfCheck(c, i) {
    return h('li', { key: i, className: cx('or-wf-check', c.weight === 'score' ? 'is-score' : 'is-must', c.status && 'or-wf-st-' + st(c.status).key), title: (c.weight || 'must') + ' · decided by ' + (c.by || 'code') + (c.aspect ? ' · looks at ' + c.aspect : '') },
      h('span', { className: 'or-wf-glyph', 'aria-hidden': 'true' }),
      h('span', { className: 'or-wf-key' }, c.key),
      h('span', { className: 'or-wf-aspect' }, h(Icon, { name: c.by === 'judge' ? 'gavel' : 'braces', size: 10 }), (c.by === 'judge' ? 'judge' : 'code') + (c.aspect ? ' · ' + c.aspect : '')));
  }
  function WorkflowDiagram(p) {
    var steps = p.steps || [], cols = [];
    cols.push({ kind: 'start', name: (p.start && p.start.name) || 'start', meta: p.start && p.start.meta, checks: [] });
    steps.forEach(function (s) { cols.push(s); });
    if (p.end && p.end.checks && p.end.checks.length) cols.push({ kind: 'end', name: 'at the end', meta: p.end.meta || 'checks on the final state', checks: p.end.checks, status: p.end.status });
    var person = p.person && p.person.name;
    return h('div', { className: 'or-wf', role: 'list', 'aria-label': p.label || 'Workflow', style: { '--or-wf-n': cols.length } },
      cols.map(function (c, i) {
        var conv = c.kind === 'conversation', prev = cols[i - 1], next = cols[i + 1];
        var bandStart = conv && !(prev && prev.kind === 'conversation'), bandEnd = conv && !(next && next.kind === 'conversation');
        var key = c.status ? st(c.status).key : '';
        var icon = c.kind === 'start' ? 'store' : c.kind === 'end' ? 'flag' : conv ? 'chat' : 'message';
        var kindWord = c.kind === 'start' ? 'starting project' : c.kind === 'end' ? 'end' : conv ? 'conversation' : 'one message';
        return h('div', { key: i, role: 'listitem', className: cx('or-wf-col', 'or-enter', 'is-' + c.kind, key && 'or-wf-st-' + key, c.selected && 'is-sel', i === 0 && 'is-first', i === cols.length - 1 && 'is-last'), style: { '--i': i + 1 } },
          h('div', { className: cx('or-wf-band', conv && 'is-on', bandStart && 'is-start', bandEnd && 'is-end') },
            bandStart && person ? h('span', { className: 'or-wf-band-label', title: 'conversation with ' + person }, h(Pointer, { tone: 'niebla', size: 12 }), bandEnd ? null : 'with ' + person) : null),
          h('div', { className: 'or-wf-rail' }, h('span', { className: 'or-wf-node' }, h(Icon, { name: icon, size: 14 }))),
          h('div', { className: 'or-wf-head' },
            h('span', { className: 'or-wf-name' }, c.n ? h('span', { className: 'or-wf-n' }, c.n) : null, c.name),
            h('span', { className: 'or-wf-kind' }, kindWord + (c.result ? ' · ' + c.result : ''))),
          c.prompt ? h('p', { className: 'or-wf-prompt' }, c.prompt) : c.meta ? h('p', { className: 'or-wf-prompt is-meta' }, c.meta) : null,
          c.checks && c.checks.length ? h('ul', { className: 'or-wf-checks', 'aria-label': 'Checks after ' + c.name }, c.checks.map(WfCheck)) : null);
      }));
  }

  /* ---------- PersonCard (the simulated person) ---------- */
  function PersonCard(p) {
    function list(title, items, cls) {
      return items && items.length ? h('div', { className: 'or-person-group' }, h('span', { className: 'or-mono-xs or-faint' }, title),
        h('ul', { className: cx('or-person-list', cls) }, items.map(function (t, i) { return h('li', { key: i }, t); }))) : null;
    }
    return h('section', { className: cx('or-person', p.wide && 'is-wide'), 'aria-label': 'Simulated person' },
      h('div', { className: 'or-person-head' }, h('span', { className: 'or-bob', style: { display: 'inline-flex' } }, h(Pointer, { tone: p.tone || 'niebla', size: 22 })),
        h('div', { className: 'or-person-id' }, h('span', { className: 'or-person-name' }, p.name), p.file ? h('span', { className: 'or-mono-xs or-faint' }, p.file) : null)),
      h('div', { className: 'or-person-about' },
        p.who ? h('p', { className: 'or-person-who' }, p.who) : null,
        p.talks ? h('p', { className: 'or-person-talks' }, h('span', { className: 'or-mono-xs or-faint' }, 'talks '), p.talks) : null),
      list('wants', p.wants), list('knows and decided', p.knows), list('has not decided', p.undecided, 'is-open'),
      h('p', { className: 'or-person-note' }, 'Answers only from this description. If it invents something, the trial is marked invalid.'));
  }

  /* ---------- PassChart (evolution: pass@k, pass^k, cost) ---------- */
  function PassChart(p) {
    var runs = p.runs || [], w = p.width || 720, ht = p.height || 160;
    var L = 34, Rr = 34, T = 10, B = 22, iw = w - L - Rr, ih = ht - T - B;
    var n = runs.length;
    var xs = function (i) { return L + (n === 1 ? iw / 2 : i / (n - 1) * iw); };
    var ys = function (v) { return T + (1 - v) * ih; };
    var maxCost = Math.max.apply(null, runs.map(function (r) { return r.cost || 0; }).concat([1]));
    var atk = runs.map(function (r, i) { return xs(i) + ',' + ys(r.atk); });
    var powk = runs.map(function (r, i) { return xs(i) + ',' + ys(r.powk); });
    var band = atk.concat(powk.slice().reverse()).join(' ');
    var bw = Math.min(18, iw / Math.max(n, 1) * 0.5);
    return h('figure', { className: 'or-chart' },
      h('svg', { width: '100%', viewBox: '0 0 ' + w + ' ' + ht, role: 'img', 'aria-label': p.label || 'pass@k and pass^k per run' },
        [0, 0.5, 1].map(function (g) { return h(F, { key: g }, h('line', { x1: L, x2: w - Rr, y1: ys(g), y2: ys(g), stroke: 'var(--chart-grid)' }), h('text', { x: L - 8, y: ys(g) + 4, textAnchor: 'end', className: 'or-axis' }, Math.round(g * 100) + '%')); }),
        h('text', { x: w - Rr + 8, y: ys(1) + 4, className: 'or-axis' }, '$' + Math.round(maxCost)),
        runs.map(function (r, i) { var bh = (r.cost || 0) / maxCost * ih * 0.6; return h('rect', { key: 'c' + i, className: 'or-grow', style: { '--i': i }, x: xs(i) - bw / 2, y: T + ih - bh, width: bw, height: bh, rx: 2, fill: 'var(--chart-cost)' }); }),
        p.fingerprintAt != null ? h('g', null, h('line', { x1: (xs(p.fingerprintAt) + xs(p.fingerprintAt - 1)) / 2, x2: (xs(p.fingerprintAt) + xs(p.fingerprintAt - 1)) / 2, y1: T - 4, y2: T + ih, stroke: 'var(--status-unstable)', strokeDasharray: '3 3' }),
          h('text', { x: (xs(p.fingerprintAt) + xs(p.fingerprintAt - 1)) / 2 + 5, y: T + ih - 4, className: 'or-axis', style: { fill: 'var(--status-unstable)' } }, 'case changed')) : null,
        n > 1 ? h('polygon', { points: band, fill: 'var(--chart-band)', opacity: 0.85, className: 'or-fade' }) : null,
        h('polyline', { points: atk.join(' '), fill: 'none', stroke: 'var(--chart-passatk)', strokeWidth: 2, strokeLinejoin: 'round', pathLength: 1, className: 'or-draw' }),
        h('polyline', { points: powk.join(' '), fill: 'none', stroke: 'var(--chart-passpowk)', strokeWidth: 2, strokeLinejoin: 'round', pathLength: 1, className: 'or-draw or-draw-2' }),
        runs.map(function (r, i) {
          var sel = (p.selected || []).indexOf(i) >= 0;
          return h('g', { key: 'p' + i, className: 'or-pop', style: { '--i': i } },
            sel ? h('circle', { cx: xs(i), cy: ys(r.powk), r: 7, fill: 'none', stroke: 'var(--seal)', strokeWidth: 2 }) : null,
            h('circle', { cx: xs(i), cy: ys(r.atk), r: 3, fill: 'var(--bg)', stroke: 'var(--chart-passatk)', strokeWidth: 2 }),
            h('circle', { cx: xs(i), cy: ys(r.powk), r: 3.5, fill: 'var(--chart-passpowk)' }),
            r.label ? h('text', { x: xs(i), y: ht - 6, textAnchor: 'middle', className: 'or-axis' }, r.label) : null);
        })),
      p.legend !== false ? h('figcaption', { className: 'or-legend' },
        h('span', null, h('i', { className: 'or-key', style: { background: 'var(--chart-passpowk)' } }), 'pass^k · all trials pass'),
        h('span', null, h('i', { className: 'or-key or-key-ring', style: { borderColor: 'var(--chart-passatk)' } }), 'pass@k · any trial passes'),
        h('span', null, h('i', { className: 'or-key', style: { background: 'var(--chart-band)' } }), 'instability'),
        h('span', null, h('i', { className: 'or-key', style: { background: 'var(--chart-cost)' } }), 'cost')) : null);
  }

  /* ---------- Scatter (variant A vs B) ---------- */
  function Scatter(p) {
    var pts = p.points || [], s = p.size || 220, m = 28, iw = s - m - 10;
    var x = function (v) { return m + v * iw; }, y = function (v) { return 10 + (1 - v) * iw; };
    return h('figure', { className: 'or-chart' },
      h('svg', { width: s, height: s, viewBox: '0 0 ' + s + ' ' + s, role: 'img', 'aria-label': p.label || 'score per example, variant A vs B' },
        h('rect', { x: m, y: 10, width: iw, height: iw, fill: 'none', stroke: 'var(--chart-grid)' }),
        h('line', { x1: x(0), y1: y(0), x2: x(1), y2: y(1), stroke: 'var(--line-strong)', strokeDasharray: '3 3' }),
        pts.map(function (q, i) {
          var flip = (q.a >= 0.5) !== (q.b >= 0.5);
          return flip ? h('rect', { key: i, x: x(q.a) - 4, y: y(q.b) - 4, width: 8, height: 8, fill: 'var(--seal)' }) : h('circle', { key: i, cx: x(q.a), cy: y(q.b), r: 3.5, fill: 'var(--ink-muted)', opacity: 0.8 });
        }),
        h('text', { x: m + iw / 2, y: s - 4, textAnchor: 'middle', className: 'or-axis' }, p.xLabel || 'filter'),
        h('text', { x: 10, y: 10 + iw / 2, textAnchor: 'middle', className: 'or-axis', transform: 'rotate(-90 10 ' + (10 + iw / 2) + ')' }, p.yLabel || 'all')),
      h('figcaption', { className: 'or-legend' }, h('span', null, h('i', { className: 'or-key', style: { background: 'var(--seal)', borderRadius: 0 } }), 'flipped between variants')));
  }


  /* ---------- ParticleField (living background, Antigravity-like) ---------- */
  function ParticleField(p) {
    var ref = React.useRef(null);
    var density = p.density || 1;
    React.useEffect(function () {
      var cv = ref.current;
      if (!cv || !cv.getContext) return undefined;
      var ctx = cv.getContext('2d');
      var dpr = Math.min(2, window.devicePixelRatio || 1);
      var W = 0, H = 0, pts = [], raf = 0, t0 = 0, mouse = { x: -9999, y: -9999 };
      var mq = window.matchMedia ? window.matchMedia('(prefers-reduced-motion: reduce)') : { matches: false };
      var ink = 'rgb(140,144,151)', accent = 'rgb(255,138,76)';
      function readColors() {
        var cs = getComputedStyle(cv);
        ink = cs.color || ink;
        accent = cs.getPropertyValue('--or-pf-accent').trim() || accent;
      }
      function seed() {
        var n = Math.round((W * H) / 1500 * density);
        pts = [];
        for (var i = 0; i < n; i++) {
          var z = Math.random();
          pts.push({ x: Math.random() * W, y: Math.random() * H, z: z, vx: 0, vy: 0, ph: Math.random() * 6.28, a: i % 23 === 0 });
        }
      }
      function size() {
        var r = cv.getBoundingClientRect();
        W = Math.max(1, r.width); H = Math.max(1, r.height);
        cv.width = Math.round(W * dpr); cv.height = Math.round(H * dpr);
        ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
        readColors(); seed();
      }
      function frame(t) {
        if (!t0) t0 = t;
        var dt = Math.min(48, t - (frame.last || t)); frame.last = t;
        var time = (t - t0) / 1000;
        ctx.clearRect(0, 0, W, H);
        for (var i = 0; i < pts.length; i++) {
          var q = pts[i];
          var sp = 0.25 + q.z * 0.6;
          var fx = Math.sin(q.y * 0.012 + time * 0.35 + q.ph) * 0.35 * sp + 0.18 * sp;
          var fy = Math.cos(q.x * 0.010 - time * 0.30 + q.ph) * 0.28 * sp;
          var dx = q.x - mouse.x, dy = q.y - mouse.y, d2 = dx * dx + dy * dy;
          if (d2 < 14400) { var f = (1 - d2 / 14400) * 2.2; var d = Math.sqrt(d2) || 1; q.vx += dx / d * f; q.vy += dy / d * f; }
          q.vx *= 0.9; q.vy *= 0.9;
          q.x += (fx + q.vx) * dt / 16; q.y += (fy + q.vy) * dt / 16;
          if (q.x > W + 8) q.x = -8; if (q.x < -8) q.x = W + 8;
          if (q.y > H + 8) q.y = -8; if (q.y < -8) q.y = H + 8;
          drawPt(q);
        }
        raf = requestAnimationFrame(frame);
      }
      function drawPt(q) {
        ctx.globalAlpha = 0.18 + q.z * 0.62;
        ctx.fillStyle = q.a ? accent : ink;
        var r = 0.6 + q.z * 1.5;
        if (q.a) ctx.fillRect(q.x - r, q.y - r, r * 2, r * 2);
        else { ctx.beginPath(); ctx.arc(q.x, q.y, r, 0, 6.2832); ctx.fill(); }
      }
      function still() {
        ctx.clearRect(0, 0, W, H);
        for (var i = 0; i < pts.length; i++) drawPt(pts[i]);
      }
      function start() { cancelAnimationFrame(raf); if (mq.matches) still(); else raf = requestAnimationFrame(frame); }
      function onMove(e) { var r = cv.getBoundingClientRect(); mouse.x = e.clientX - r.left; mouse.y = e.clientY - r.top; }
      function onLeave() { mouse.x = -9999; mouse.y = -9999; }
      size(); start();
      var host = cv.parentElement || cv;
      host.addEventListener('pointermove', onMove);
      host.addEventListener('pointerleave', onLeave);
      var ro = window.ResizeObserver ? new ResizeObserver(function () { size(); if (mq.matches) still(); }) : null;
      if (ro) ro.observe(cv);
      if (mq.addEventListener) mq.addEventListener('change', start);
      return function () {
        cancelAnimationFrame(raf);
        host.removeEventListener('pointermove', onMove);
        host.removeEventListener('pointerleave', onLeave);
        if (ro) ro.disconnect();
        if (mq.removeEventListener) mq.removeEventListener('change', start);
      };
    }, [density]);
    return h('canvas', { ref: ref, className: cx('or-particles', p.className), 'aria-hidden': 'true', style: { color: p.color || 'var(--scene-point)' } });
  }

  /* ---------- count-up for big numbers ---------- */
  function useCountUp(value) {
    var str = String(value == null ? '' : value);
    var m = /^(\D*)(\d+(?:\.\d+)?)(.*)$/.exec(str);
    var target = m ? parseFloat(m[2]) : null;
    var dec = m && m[2].indexOf('.') >= 0 ? m[2].split('.')[1].length : 0;
    var st = React.useState(target == null ? null : 0);
    React.useEffect(function () {
      if (target == null) return undefined;
      var mq = window.matchMedia ? window.matchMedia('(prefers-reduced-motion: reduce)') : { matches: false };
      if (mq.matches) { st[1](target); return undefined; }
      var raf = 0, t0 = 0, dur = 900;
      function step(t) { if (!t0) t0 = t; var k = Math.min(1, (t - t0) / dur); k = 1 - Math.pow(1 - k, 3); st[1](target * k); if (k < 1) raf = requestAnimationFrame(step); }
      raf = requestAnimationFrame(step);
      return function () { cancelAnimationFrame(raf); };
    }, [target]);
    if (target == null || st[0] == null) return value;
    return m[1] + st[0].toFixed(dec) + m[3];
  }

  /* ---------- CaseField (3D overview poster) ---------- */
  function CaseField(p) {
    var rows = p.rows || [], w = p.width || 600, ht = p.height || 340;
    var cw = p.cell || 46, ox = p.originX || 300, oy = p.originY || 96;
    var iso = function (c, r, z) { return [ox + (c - r) * cw * 0.866, oy + (c + r) * cw * 0.5 - z]; };
    var pt = function (a) { return a[0].toFixed(1) + ',' + a[1].toFixed(1); };
    var cols = [];
    rows.forEach(function (row, ri) {
      row.cells.forEach(function (cell, ci) { cols.push({ r: ri, c: ci, v: cell.rate, s: cell.status }); });
    });
    cols.sort(function (a, b) { return (a.r + a.c) - (b.r + b.c); });
    var g = 0.16;
    var drift = [];
    for (var di = 0; di < 26; di++) { var gx = (di * 97) % w, gy = 20 + (di * 53) % (ht - 40); drift.push(h('circle', { key: 'd' + di, cx: gx, cy: gy, r: 0.8 + (di % 3) * 0.5, className: 'or-drift', style: { '--i': di }, fill: 'var(--scene-point)', opacity: 0.35 + (di % 4) * 0.12 })); }
    return h('figure', { className: cx('or-field3d', p.bare && 'or-field3d-bare') },
      h('svg', { width: '100%', viewBox: '0 0 ' + w + ' ' + ht, role: 'img', 'aria-label': p.label || '3D overview of cases: height is pass rate, colour is status' },
        drift,
        rows.map(function (row, ri) { return row.cells.map(function (cell, ci) {
          var f = [iso(ci, ri, 0), iso(ci + 1, ri, 0), iso(ci + 1, ri + 1, 0), iso(ci, ri + 1, 0)];
          return h('polygon', { key: ri + '-' + ci, points: f.map(pt).join(' '), fill: 'none', stroke: 'var(--scene-link)', strokeWidth: 0.75 });
        }); }),
        cols.map(function (q, i) {
          var zh = 5 + q.v * (p.maxHeight || 96), key = st(q.s).key;
          var a = iso(q.c + g, q.r + g, 0), b = iso(q.c + 1 - g, q.r + g, 0), c = iso(q.c + 1 - g, q.r + 1 - g, 0), d = iso(q.c + g, q.r + 1 - g, 0);
          var up = function (P) { return [P[0], P[1] - zh]; };
          var col = 'var(--status-' + key + ')';
          return h('g', { key: i, className: 'or-col', style: { '--i': i } },
            h('title', null, rows[q.r].role + ' · run ' + (q.c + 1) + ' · ' + Math.round(q.v * 100) + '% passed'),
            h('polygon', { points: [up(a), up(b), up(c), up(d)].map(pt).join(' '), fill: col }),
            h('polygon', { points: [d, c, up(c), up(d)].map(pt).join(' '), fill: col }),
            h('polygon', { points: [d, c, up(c), up(d)].map(pt).join(' '), fill: '#000', opacity: 0.28 }),
            h('polygon', { points: [b, c, up(c), up(b)].map(pt).join(' '), fill: col }),
            h('polygon', { points: [b, c, up(c), up(b)].map(pt).join(' '), fill: '#000', opacity: 0.45 }));
        }),
        rows.map(function (row, ri) { var P = iso(-1.1, ri + 0.5, 0); return h('text', { key: 'l' + ri, x: P[0] - 4, y: P[1] + 4, textAnchor: 'end', className: 'or-axis or-halo', fill: 'var(--on-surface-ink)' }, row.role); }),
        (function () { var P = iso(rows[0] ? rows[0].cells.length : 0, 0.2, 0); return h('text', { x: P[0] + 8, y: P[1] + 4, className: 'or-axis', fill: 'var(--on-surface-ink)' }, 'newest run →'); })()),
      p.caption ? h('figcaption', { className: 'or-field3d-cap' }, p.caption) : null);
  }

  /* ---------- Overlays ---------- */
  function Tooltip(p) {
    return h('span', { className: 'or-tip-anchor' }, p.children,
      h('span', { role: 'tooltip', className: cx('or-tip', p.open && 'is-open', 'or-tip-' + (p.side || 'top')) }, p.content));
  }
  function Sheet(p) {
    return h('aside', { className: 'or-sheet or-slide-in', role: 'dialog', 'aria-label': p.title, style: p.width ? { width: p.width } : null },
      h('header', { className: 'or-sheet-head' },
        h('div', null, p.eyebrow ? h('div', { className: 'eyebrow or-faint' }, p.eyebrow) : null, h('h2', { className: 'title-2 or-display', style: { margin: 0 } }, p.title)),
        h(Button, { variant: 'ghost', icon: 'x', 'aria-label': 'Close', kbd: 'esc' })),
      h('div', { className: 'or-sheet-body' }, p.children),
      p.footer ? h('footer', { className: 'or-sheet-foot' }, p.footer) : null);
  }
  function Toast(p) {
    var s = p.status ? st(p.status) : null;
    return h('div', { className: 'or-toast', role: 'status' },
      s ? h(StatusDot, { status: p.status, size: 10 }) : p.pointer ? h(Pointer, { tone: p.pointer, size: 18 }) : null,
      h('div', { className: 'or-toast-text' }, h('span', { className: 'label' }, p.title), p.body ? h('span', { className: 'body-sm or-muted' }, p.body) : null),
      p.action ? h(Button, { variant: 'ghost', size: 'sm' }, p.action) : null);
  }
  function WarningBand(p) {
    return h('div', { className: 'or-warnband', role: 'note' }, h(Icon, { name: 'alert', size: 16 }), h('span', null, p.children));
  }

  /* ---------- Code ---------- */
  function hlLine(text) {
    var m = /^(\s*\$?\s*)(openrecord)(\s.*)?$/.exec(text);
    if (m) return [m[1], h('span', { key: 'k', className: 'or-code-cmd' }, m[2]), m[3] || ''];
    var c = /^(\s*)(#.*)$/.exec(text);
    if (c) return [c[1], h('span', { key: 'c', className: 'or-code-comment' }, c[2])];
    var kv = /^(\s*-?\s*)([A-Za-z_][\w-]*)(:)(.*)$/.exec(text);
    if (kv) return [kv[1], h('span', { key: 'k', className: 'or-code-key' }, kv[2]), kv[3], h('span', { key: 'v', className: 'or-code-val' }, kv[4])];
    return text;
  }
  function CodeBlock(p) {
    var lines = (p.code || '').replace(/\n$/, '').split('\n');
    var marks = p.marks || {};
    return h('figure', { className: 'or-code' },
      p.title ? h('figcaption', { className: 'or-code-title' }, h(Icon, { name: p.language === 'sh' ? 'terminal' : 'file', size: 14 }), h('span', { className: 'or-mono-sm' }, p.title), p.language ? h('span', { className: 'or-mono-xs or-faint', style: { marginLeft: 'auto' } }, p.language) : null) : null,
      h('pre', { className: 'or-code-pre' }, lines.map(function (l, i) {
        var mk = marks[i + 1];
        return h('div', { key: i, className: cx('or-code-line', mk && 'or-code-mark-' + mk.type) },
          p.lineNumbers !== false ? h('span', { className: 'or-code-n', 'aria-hidden': 'true' }, i + 1) : null,
          h('code', null, hlLine(l) || ' '),
          mk && mk.text ? h('span', { className: 'or-code-note' }, mk.text) : null);
      })));
  }
  function InlineDiff(p) {
    var add = 0, del = 0;
    (p.lines || []).forEach(function (l) { if (l.type === 'add') add++; if (l.type === 'del') del++; });
    return h('figure', { className: 'or-diff' },
      h('figcaption', { className: 'or-code-title' }, h(Icon, { name: 'file', size: 14 }), h('span', { className: 'or-mono-sm' }, p.file),
        h('span', { className: 'or-mono-xs', style: { marginLeft: 'auto', color: 'var(--diff-added)' } }, '+' + add), h('span', { className: 'or-mono-xs', style: { color: 'var(--diff-removed)' } }, '−' + del)),
      h('pre', { className: 'or-code-pre' }, (p.lines || []).map(function (l, i) {
        return h('div', { key: i, className: cx('or-diff-line', 'or-diff-' + l.type) },
          h('span', { className: 'or-code-n', 'aria-hidden': 'true' }, l.n || ''),
          h('span', { className: 'or-diff-sign', 'aria-hidden': 'true' }, l.type === 'add' ? '+' : l.type === 'del' ? '−' : ' '),
          h('span', { className: 'or-sr' }, l.type === 'add' ? 'added: ' : l.type === 'del' ? 'removed: ' : ''),
          h('code', null, l.text || ' '));
      })));
  }

  /* ---------- Agent ---------- */
  function ChatBubble(p) {
    var agent = p.from === 'agent';
    return h('div', { className: cx('or-chat', agent ? 'or-chat-agent' : 'or-chat-person') },
      h('div', { className: 'or-chat-who' }, agent ? h(Pointer, { tone: p.tone || 'tinta', size: 16 }) : h('span', { className: 'or-avatar', 'aria-hidden': 'true' }, (p.name || 'You').charAt(0)), h('span', { className: 'or-mono-xs' }, p.name || (agent ? 'agent' : 'you')), p.meta ? h('span', { className: 'or-mono-xs or-faint' }, p.meta) : null),
      h('div', { className: 'or-chat-bubble body' }, p.children));
  }
  function TimelineItem(it, i, open, toggle) {
    if (it.kind === 'message') return h('li', { key: i, className: 'or-tl-item or-tl-msg' }, h(ChatBubble, { from: it.from, tone: it.tone, name: it.name, meta: it.meta }, it.text));
    if (it.kind === 'running') return h('li', { key: i, className: 'or-tl-item or-tl-running' }, h('span', { className: 'or-tl-node' }, h(StatusDot, { status: 'running', size: 8 })),
      h('div', { className: 'or-tl-row or-shimmer' }, h('span', { className: 'or-mono-sm' }, it.label), h('span', { className: 'or-mono-xs or-faint' }, it.meta)));
    if (it.kind === 'check') {
      var cs = st(it.status);
      return h('li', { key: i, id: it.anchor, className: cx('or-tl-item', 'or-tl-check', it.selected && 'is-sel'), style: { '--or-c': 'var(--status-' + cs.key + ')' } },
        h('span', { className: 'or-tl-node' }, h('span', { className: 'or-tl-pin' })),
        h('div', { className: 'or-tl-checkbody' },
          h('div', { className: 'or-tl-checkhead' },
            h('span', { className: 'or-tl-verdict' }, cs.word),
            h('span', { className: 'or-mono', style: { fontWeight: 500 } }, it.key),
            h('span', { className: 'or-mono-xs or-faint' }, (it.weight || 'must') + ' · ' + (it.by === 'judge' ? 'judge' : 'code')),
            h(Icon, { name: it.by === 'judge' ? 'gavel' : 'braces', size: 12, className: 'or-faint' })),
          it.why ? h('p', { className: 'or-tl-why' }, it.why) : null));
    }
    if (it.kind === 'step') return h('li', { key: i, className: 'or-tl-step' }, h('span', { className: 'title-3' }, it.label), it.meta ? h('span', { className: 'or-mono-xs or-faint' }, it.meta) : null);
    var isOr = /^openrecord\b/.test(it.command || '');
    return h('li', { key: i, className: cx('or-tl-item', it.highlight && 'is-linked') },
      h('span', { className: 'or-tl-node' }, h(StatusDot, { status: it.status || 'passed', size: 8 })),
      h('div', { className: 'or-tl-tool' },
        h('button', { type: 'button', className: 'or-tl-row', 'aria-expanded': open, onClick: toggle },
          h(Icon, { name: open ? 'chevronDown' : 'chevronRight', size: 14 }),
          h('span', { className: 'or-tl-tool-kind or-mono-xs' }, it.tool || 'bash'),
          h('span', { className: cx('or-mono-sm', 'or-tl-cmd', isOr && 'is-openrecord') }, it.command),
          it.duration ? h('span', { className: 'or-mono-xs or-faint', style: { marginLeft: 'auto' } }, it.duration) : null),
        open && it.result ? h('pre', { className: 'or-tl-result or-mono-sm' }, it.result) : null));
  }
  function AgentTimeline(p) {
    var s = React.useState(p.openIndex != null ? p.openIndex : -1);
    return h('ol', { className: 'or-tl' }, (p.items || []).map(function (it, i) {
      var el = TimelineItem(it, i, s[0] === i, function () { s[1](s[0] === i ? -1 : i); });
      return React.cloneElement(el, { style: Object.assign({ '--i': i }, el.props.style || {}), className: cx(el.props.className, 'or-enter') });
    }));
  }

  /* ---------- EmptyState with the hero object (poster) ---------- */
  function heroPoints() {
    var pts = [], seed = 7;
    function rnd() { seed = (seed * 9301 + 49297) % 233280; return seed / 233280; }
    for (var i = 0; i < 90; i++) {
      var t = rnd(); var x = 20 + Math.pow(t, 1.2) * 230, y = 40 + rnd() * 200 + Math.sin(x / 30) * 10;
      pts.push({ x: x, y: y, r: 0.8 + rnd() * 1.4, o: 0.25 + t * 0.6 });
    }
    return pts;
  }
  var HERO = null;
  function HeroObject(p) {
    if (!HERO) HERO = heroPoints();
    var slab = function (x, y, w, d, cls, seal, key) {
      var top = [[x, y], [x + w, y - w * 0.36], [x + w + d, y - w * 0.36 + d * 0.5], [x + d, y + d * 0.5]];
      var pt = top.map(function (q) { return q.join(','); }).join(' ');
      var side = [[x, y], [x + d, y + d * 0.5], [x + d, y + d * 0.5 + 5], [x, y + 5]].map(function (q) { return q.join(','); }).join(' ');
      var side2 = [[x + d, y + d * 0.5], [x + w + d, y - w * 0.36 + d * 0.5], [x + w + d, y - w * 0.36 + d * 0.5 + 5], [x + d, y + d * 0.5 + 5]].map(function (q) { return q.join(','); }).join(' ');
      return h('g', { key: key },
        h('polygon', { points: side, className: cls, opacity: 0.55 }),
        h('polygon', { points: side2, className: cls, opacity: 0.75 }),
        h('polygon', { points: pt, className: cls }),
        seal ? (function () {
          var ux = 1, uy = -0.36, vx = 1, vy = 0.5;
          var o = [x + ux * (w - 16) + vx * (d - 14), y + uy * (w - 16) + vy * (d - 14)];
          var q = [o, [o[0] + ux * 9, o[1] + uy * 9], [o[0] + ux * 9 + vx * 9, o[1] + uy * 9 + vy * 9], [o[0] + vx * 9, o[1] + vy * 9]];
          return h('polygon', { points: q.map(function (z) { return z.join(','); }).join(' '), className: 'or-hero-seal' });
        })() : null);
    };
    return h('svg', { className: 'or-hero', viewBox: '0 0 520 280', width: '100%', role: 'img', 'aria-label': p.label || 'Points of the store settling into decision and spec records, linked, each closed with the seal' },
      HERO.map(function (q, i) { return h('circle', { key: i, cx: q.x, cy: q.y, r: q.r, className: 'or-hero-pt', opacity: q.o }); }),
      h('path', { d: 'M330 110 L392 150 M330 110 L300 196 M392 150 L380 224', className: 'or-hero-link' }),
      slab(270, 118, 84, 46, 'or-hero-decision', true, 'a'),
      slab(336, 160, 96, 52, 'or-hero-spec', true, 'b'),
      slab(244, 204, 80, 44, 'or-hero-decision', false, 'c'),
      slab(324, 240, 92, 48, 'or-hero-spec', false, 'd'),
      h('g', { transform: 'translate(226 168) scale(0.7)' }, PointerGlyph('niebla')));
  }
  function EmptyState(p) {
    return h('section', { className: 'or-empty' },
      h('div', { className: 'or-empty-scene' }, h(ParticleField, { density: 0.6 }), h('div', { className: 'or-empty-glow', 'aria-hidden': 'true' }), h(HeroObject, null),
        h('span', { className: 'or-mono-xs or-empty-poster' }, 'poster · three.js scene loads on top')),
      h('div', { className: 'or-empty-text' },
        p.eyebrow ? h('span', { className: 'eyebrow or-faint' }, p.eyebrow) : null,
        h('h2', { className: 'or-empty-title' }, p.title),
        p.body ? h('p', { className: 'body or-muted', style: { margin: 0 } }, p.body) : null,
        p.action || p.secondary ? h('div', { className: 'or-row' }, p.action ? h(Button, { variant: 'primary', pill: true, size: 'lg', icon: p.actionIcon }, p.action) : null, p.secondary ? h(Button, { variant: 'ghost', size: 'lg' }, p.secondary) : null) : null,
        p.command ? h('code', { className: 'or-mono-sm or-empty-cmd' }, '$ ' + p.command) : null));
  }

  var api = { Logo: Logo, Pointer: Pointer, Seal: Seal, Icon: Icon, Button: Button, Input: Input, Select: Select, ToggleGroup: ToggleGroup, Tabs: Tabs, CommandPalette: CommandPalette,
    StatusBadge: StatusBadge, StatusDot: StatusDot, Pill: Pill, ModelChip: ModelChip, Delta: Delta, StatCard: StatCard, Sparkline: Sparkline, RunStrip: RunStrip, PassBar: PassBar,
    CheckGrid: CheckGrid, CaseRow: CaseRow, PassChart: PassChart, Scatter: Scatter, CaseField: CaseField, Tooltip: Tooltip, Sheet: Sheet, Toast: Toast, WarningBand: WarningBand,
    CodeBlock: CodeBlock, InlineDiff: InlineDiff, AgentTimeline: AgentTimeline, ChatBubble: ChatBubble, EmptyState: EmptyState, HeroObject: HeroObject, ParticleField: ParticleField, CaseCard: CaseCard, Constellation: Constellation, WorkflowDiagram: WorkflowDiagram, PersonCard: PersonCard, RunTimeline: RunTimeline, CheckMatrix: CheckMatrix, Kbd: Kbd, TONES: TONES };
  export const openrecord = api
  export default api
