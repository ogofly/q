import { prepareZXingModule, readBarcodes } from 'zxing-wasm/reader'
import wasmUrl from 'zxing-wasm/reader/zxing_reader.wasm?url'

prepareZXingModule({ overrides: { locateFile: () => wasmUrl } })

export interface CodeRect {
  x: number
  y: number
  w: number
  h: number
}

export interface DetectedCode {
  text: string
  format: string
  rect: CodeRect
}

function clamp01(value: number): number {
  return Math.min(1, Math.max(0, value))
}

// Decodes all barcodes in a photo. Coordinates are normalized to the original
// image so they stay correct after the image is scaled on screen.
export async function decodeBarcodes(file: Blob): Promise<DetectedCode[]> {
  const bitmap = await createImageBitmap(file)
  const width = bitmap.width
  const height = bitmap.height
  bitmap.close()
  if (!width || !height) return []

  const results = await readBarcodes(file, {
    tryHarder: true,
    tryRotate: true,
    tryInvert: true,
    maxNumberOfSymbols: 16,
  })
  const codes: DetectedCode[] = []
  for (const result of results) {
    if (!result.isValid || !result.text) continue
    const points = [
      result.position.topLeft,
      result.position.topRight,
      result.position.bottomRight,
      result.position.bottomLeft,
    ]
    const xs = points.map((p) => p.x)
    const ys = points.map((p) => p.y)
    const x = clamp01(Math.min(...xs) / width)
    const y = clamp01(Math.min(...ys) / height)
    const w = Math.max(clamp01((Math.max(...xs) - Math.min(...xs)) / width), 0.01)
    const h = Math.max(clamp01((Math.max(...ys) - Math.min(...ys)) / height), 0.01)
    codes.push({
      text: result.text,
      format: result.format,
      rect: { x: Math.min(x, 1 - w), y: Math.min(y, 1 - h), w, h },
    })
  }
  return codes
}
