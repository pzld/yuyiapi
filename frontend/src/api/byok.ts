import { apiClient } from '@/api/client'

export const BYOK_SETTINGS_PATH = '/user/byok'

export interface BYOKSettings {
  providers: { id: string; name: string }[]
  credentials: { provider: string; models: string[] }[]
  enabled_key_ids: number[]
  usage: {
    requests: number
    metered_requests: number
    input_tokens: number
    output_tokens: number
    cache_read_tokens: number
    cache_reported_input_tokens: number
  }
}

export async function getBYOKSettings(): Promise<BYOKSettings> {
  const { data } = await apiClient.get<BYOKSettings>(BYOK_SETTINGS_PATH)
  return data
}
