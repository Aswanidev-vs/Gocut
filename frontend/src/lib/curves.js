export function computeSpline(points) {
  const n = points.length - 1
  if (n === 0) return () => points[0].y
  if (n === 1) {
    return (x) => {
      const p0 = points[0]
      const p1 = points[1]
      return p0.y + (p1.y - p0.y) * ((x - p0.x) / (p1.x - p0.x))
    }
  }

  const a = points.map(p => p.y)
  const h = []
  for (let i = 0; i < n; i++) h.push(points[i + 1].x - points[i].x)

  const alpha = [0]
  for (let i = 1; i < n; i++) {
    alpha.push((3 / h[i]) * (a[i + 1] - a[i]) - (3 / h[i - 1]) * (a[i] - a[i - 1]))
  }

  const c = new Array(n + 1).fill(0)
  const l = new Array(n + 1).fill(1)
  const mu = new Array(n + 1).fill(0)
  const z = new Array(n + 1).fill(0)

  for (let i = 1; i < n; i++) {
    l[i] = 2 * (points[i + 1].x - points[i - 1].x) - h[i - 1] * mu[i - 1]
    mu[i] = h[i] / l[i]
    z[i] = (alpha[i] - h[i - 1] * z[i - 1]) / l[i]
  }

  const b = new Array(n).fill(0)
  const d = new Array(n).fill(0)

  for (let j = n - 1; j >= 0; j--) {
    c[j] = z[j] - mu[j] * c[j + 1]
    b[j] = (a[j + 1] - a[j]) / h[j] - h[j] * (c[j + 1] + 2 * c[j]) / 3
    d[j] = (c[j + 1] - c[j]) / (3 * h[j])
  }

  return (x) => {
    if (x <= points[0].x) return a[0]
    if (x >= points[n].x) return a[n]
    let j = 0
    for (let i = 0; i < n; i++) {
      if (x >= points[i].x && x <= points[i + 1].x) {
        j = i
        break
      }
    }
    const dx = x - points[j].x
    return a[j] + b[j] * dx + c[j] * dx * dx + d[j] * dx * dx * dx
  }
}

export function parseCurvesFilter(curvesStr) {
  const result = { master: [], red: [], green: [], blue: [] }
  if (!curvesStr) return result

  const parts = curvesStr.split(':')
  for (const part of parts) {
    const [chName, pathStr] = part.split('=')
    if (!chName || !pathStr) continue
    const cleanPath = pathStr.replace(/'/g, '')
    const pts = cleanPath.split(' ').filter(Boolean).map(str => {
      const [x, y] = str.split('/')
      return { x: parseFloat(x) * 100, y: parseFloat(y) * 100 }
    })
    if (result[chName]) result[chName] = pts
  }
  return result
}

function getValuesFromPoints(points) {
  if (!points || points.length === 0) {
    // Identity mapping
    const vals = []
    for (let i = 0; i < 256; i++) vals.push(i / 255)
    return vals
  }
  const spline = computeSpline(points)
  const vals = []
  for (let i = 0; i < 256; i++) {
    const x = (i / 255) * 100
    const y = spline(x)
    vals.push(Math.max(0, Math.min(100, y)) / 100)
  }
  return vals
}

function combinedCurveValues(parsed) {
  const masterVals = getValuesFromPoints(parsed.master)
  const redVals = getValuesFromPoints(parsed.red)
  const greenVals = getValuesFromPoints(parsed.green)
  const blueVals = getValuesFromPoints(parsed.blue)

  const pick = (vals) => vals.map(v => masterVals[Math.max(0, Math.min(255, Math.round(v * 255)))])
  return { r: pick(redVals), g: pick(greenVals), b: pick(blueVals) }
}

export function getCombinedTables(curvesStr) {
  const v = combinedCurveValues(parseCurvesFilter(curvesStr))
  const toStr = (arr) => arr.map(n => n.toFixed(4)).join(' ')
  return { r: toStr(v.r), g: toStr(v.g), b: toStr(v.b) }
}

// --- Realtime grade tables -------------------------------------------------
// The backend still frame bakes the exact ffmpeg grade (colorbalance, curves,
// LUT…). For live feedback on raw media — and as a delta over a stale still —
// the frontend evaluates an approximation of the same grade as per-channel
// lookup tables. Lift/gamma/gain map directly; temp/tint/highlights/shadows
// fold into per-channel gain/lift offsets, close in spirit to ffmpeg's
// colorbalance. Exactness still comes from the backend frame when it lands.
const GRADE_PARAM_KEYS = [
  'temp', 'tint', 'highlights', 'shadows',
  'liftR', 'liftG', 'liftB', 'gammaR', 'gammaG', 'gammaB', 'gainR', 'gainG', 'gainB',
]

function pickGradeParams(color) {
  const out = {}
  if (!color) return out
  for (const k of GRADE_PARAM_KEYS) if (color[k]) out[k] = color[k]
  if (color.curves) out.curves = color.curves
  return out
}

export function hasGradeTableParams(color) {
  return Object.keys(pickGradeParams(color)).length > 0
}

function channelGrade(color, ch) {
  const lift = (color['lift' + ch] || 0) / 100 + (color.shadows || 0) / 200
  const gamma = Math.max(0.1, 1 + (color['gamma' + ch] || 0) / 100)
  let gain = 1 + (color['gain' + ch] || 0) / 100 + (color.highlights || 0) / 400
  const temp = (color.temp || 0) / 100
  const tint = (color.tint || 0) / 100
  if (ch === 'R') gain += temp * 0.3 - tint * 0.15
  else if (ch === 'G') gain += tint * 0.3
  else gain -= temp * 0.3 + tint * 0.15
  return { lift, gamma, gain: Math.max(0, gain) }
}

export function getGradeTableValues(color) {
  const base = combinedCurveValues(parseCurvesFilter(color?.curves))
  const out = {}
  for (const ch of ['R', 'G', 'B']) {
    const { lift, gamma, gain } = channelGrade(color || {}, ch)
    const exp = 1 / gamma
    out[ch.toLowerCase()] = base[ch.toLowerCase()].map(x =>
      Math.max(0, Math.min(1, gain * Math.pow(x, exp) + lift)))
  }
  return out
}

function tableStrings(values) {
  const toStr = (arr) => arr.map(n => n.toFixed(4)).join(' ')
  return { r: toStr(values.r), g: toStr(values.g), b: toStr(values.b) }
}

export function getGradeTables(color) {
  if (!hasGradeTableParams(color)) return null
  return tableStrings(getGradeTableValues(color))
}

// Table T such that T(baked(x)) ~= current(x): a backend still graded with
// `baked` params plus this table shows the current grade exactly once.
// Returns null when baked and current grade params are identical.
export function getDeltaGradeTables(baked, current) {
  if (JSON.stringify(pickGradeParams(baked)) === JSON.stringify(pickGradeParams(current))) return null
  const B = getGradeTableValues(baked || {})
  const C = getGradeTableValues(current || {})
  const out = {}
  for (const ch of ['r', 'g', 'b']) {
    const bArr = B[ch], cArr = C[ch]
    const t = new Array(256)
    for (let i = 0; i < 256; i++) {
      const target = i / 255
      let bestDiff = Infinity
      for (let j = 0; j < 256; j++) {
        const d = Math.abs(bArr[j] - target)
        if (d < bestDiff) bestDiff = d
      }
      // Baked tables clamp at 0/1, creating flat runs where the inverse is
      // ambiguous; the median of the run halves the worst-case error there.
      let lo = 0, hi = 255
      for (let j = 0; j < 256; j++) {
        if (Math.abs(bArr[j] - target) <= bestDiff + 1e-9) { lo = j; break }
      }
      for (let j = 255; j >= 0; j--) {
        if (Math.abs(bArr[j] - target) <= bestDiff + 1e-9) { hi = j; break }
      }
      t[i] = cArr[Math.round((lo + hi) / 2)]
    }
    out[ch] = t
  }
  return tableStrings(out)
}
