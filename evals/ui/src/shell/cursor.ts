import { type RefObject, useEffect, useRef } from 'react'

// usePointer is the design's pointer: the openrecord mark following the mouse with a little lag and lean, larger
// over what can be clicked ([data-cur], a, button), with a label over what opens. Off for touch and under
// prefers-reduced-motion (it then follows exactly, with no lean).
export function usePointer(root: RefObject<HTMLDivElement | null>, cur: RefObject<HTMLDivElement | null>) {
  const s = useRef({ x: -100, y: -100, tx: -100, ty: -100, rot: 0, raf: 0 })
  useEffect(() => {
    const el = root.current
    if (!el) return
    const reduced = () => !!window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
    const tick = () => {
      const q = s.current
      const k = reduced() ? 1 : 0.24
      q.x += (q.tx - q.x) * k
      q.y += (q.ty - q.y) * k
      const target = reduced() ? 0 : Math.max(-22, Math.min(22, (q.tx - q.x) * 0.9))
      q.rot += (target - q.rot) * 0.18
      if (cur.current) cur.current.style.transform = `translate3d(${q.x.toFixed(1)}px,${q.y.toFixed(1)}px,0) rotate(${q.rot.toFixed(2)}deg)`
      const moving = Math.abs(q.tx - q.x) > 0.2 || Math.abs(q.ty - q.y) > 0.2 || Math.abs(q.rot) > 0.1
      q.raf = moving ? requestAnimationFrame(tick) : 0
    }
    const move = (e: PointerEvent) => {
      if (e.pointerType !== 'mouse') return
      const r = el.getBoundingClientRect()
      const q = s.current
      q.tx = e.clientX - r.left
      q.ty = e.clientY - r.top
      if (el.dataset.curon !== '1') {
        el.dataset.curon = '1'
        q.x = q.tx
        q.y = q.ty
      }
      el.dataset.curin = '1'
      const hit = (e.target as Element | null)?.closest?.('[data-cur], a, button')
      const mode = hit ? hit.getAttribute('data-cur') || 'act' : ''
      if (cur.current && cur.current.dataset.mode !== mode) cur.current.dataset.mode = mode
      if (!q.raf) q.raf = requestAnimationFrame(tick)
    }
    const leave = () => {
      el.dataset.curin = '0'
    }
    const down = () => cur.current?.setAttribute('data-down', '1')
    const up = () => cur.current?.setAttribute('data-down', '0')
    el.addEventListener('pointermove', move)
    el.addEventListener('pointerleave', leave)
    el.addEventListener('pointerdown', down)
    el.addEventListener('pointerup', up)
    return () => {
      el.removeEventListener('pointermove', move)
      el.removeEventListener('pointerleave', leave)
      el.removeEventListener('pointerdown', down)
      el.removeEventListener('pointerup', up)
      if (s.current.raf) cancelAnimationFrame(s.current.raf)
    }
  }, [root, cur])
}

// useTilt tilts an element toward the mouse while it is over it (the 3D field of the Cases screen).
export function useTilt(target: RefObject<HTMLDivElement | null>) {
  useEffect(() => {
    const el = target.current
    if (!el) return
    const move = (e: PointerEvent) => {
      if (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) return
      const f = el.getBoundingClientRect()
      const nx = (e.clientX - f.left) / f.width - 0.5
      const ny = (e.clientY - f.top) / f.height - 0.5
      el.style.setProperty('--ry', `${(nx * 14).toFixed(2)}deg`)
      el.style.setProperty('--rx', `${(-ny * 12).toFixed(2)}deg`)
    }
    const leave = () => {
      el.style.setProperty('--rx', '0deg')
      el.style.setProperty('--ry', '0deg')
    }
    el.addEventListener('pointermove', move)
    el.addEventListener('pointerleave', leave)
    return () => {
      el.removeEventListener('pointermove', move)
      el.removeEventListener('pointerleave', leave)
    }
  }, [target])
}
