export type PackSizeResponse = {
  pack_sizes: number[]
}

export type PackCount = {
  size: number
  quantity: number
}

export type CalculateResponse = {
  pack_sizes: number[]
  result: {
    requested_items: number
    total_items: number
    overfill: number
    total_packs: number
    breakdown: PackCount[]
  }
}

export type ApiError = {
  error: string
}
