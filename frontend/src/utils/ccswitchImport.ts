import { buildBYOKBaseURL } from '@/api/url'
import type { GroupPlatform } from '@/types'
import { buildCodexApiKeyAuthConfig } from '@/utils/codexAuthConfig'

export const OPENAI_CC_SWITCH_CODEX_MODEL = 'gpt-6.1-sol'
export const GROK_CC_SWITCH_MODEL = 'grok-4.5'

export type CcSwitchClientType = 'claude' | 'codex' | 'gemini' | 'grokbuild' | 'opencode'
export type BYOKCcSwitchClientType = 'claude' | 'codex'

export interface CcSwitchImportConfig {
  app: CcSwitchClientType
  endpoint: string
  model?: string
}

export interface CcSwitchImportDeeplinkInput {
  baseUrl: string
  platform?: GroupPlatform | null
  clientType: CcSwitchClientType
  providerName: string
  apiKey: string
  usageScript: string
  model?: string
}

export function buildBYOKCcSwitchImportDeeplink(input: {
  baseUrl: string
  providerName: string
  apiKey: string
  model: string
  clientType: BYOKCcSwitchClientType
}): string {
  const params = new URLSearchParams({
    resource: 'provider',
    app: input.clientType,
    name: `${input.providerName} · ${input.model}`,
    endpoint: buildBYOKBaseURL(input.baseUrl),
    apiKey: input.apiKey,
    apiFormat: 'openai_chat',
    model: input.model
  })

  if (input.clientType === 'claude') {
    params.set('haikuModel', input.model)
    params.set('sonnetModel', input.model)
    params.set('opusModel', input.model)
  }

  return `ccswitch://v1/import?${params.toString()}`
}

/**
 * Balance query CC Switch runs against the imported provider. CC Switch fills
 * `{{baseUrl}}` with the provider's base URL as stored — Codex and Grok imports
 * carry a trailing `/v1` (see `withV1Endpoint`), Claude ones do not, and users
 * may edit it either way afterwards — then evaluates the script, so the URL
 * strips an existing `/v1` instead of blindly appending one (`/v1/v1/usage`
 * is a 404 and CC Switch shows "query failed").
 */
export const CC_SWITCH_USAGE_SCRIPT = `({
    request: {
      url: "{{baseUrl}}".replace(/\\/+$/, "").replace(/\\/v1$/, "") + "/v1/usage",
      method: "GET",
      headers: { "Authorization": "Bearer {{apiKey}}" }
    },
    extractor: function(response) {
      const remaining = response?.remaining ?? response?.quota?.remaining ?? response?.balance;
      const unit = response?.unit ?? response?.quota?.unit ?? "USD";
      return {
        isValid: response?.is_active ?? response?.isValid ?? true,
        remaining,
        unit
      };
    }
  })`

function withV1Endpoint(baseUrl: string): string {
  const normalizedBaseUrl = baseUrl.replace(/\/+$/, '')
  return normalizedBaseUrl.endsWith('/v1') ? normalizedBaseUrl : `${normalizedBaseUrl}/v1`
}

function withoutTrailingSlashes(baseUrl: string): string {
  return baseUrl.replace(/\/+$/, '')
}

export function ccSwitchClientEndpoint(baseUrl: string, platform: GroupPlatform, client: CcSwitchClientType): string {
  const root = withoutTrailingSlashes(baseUrl.trim()).replace(/\/v1(?:beta)?$/i, '')
  if (client === 'grokbuild' || client === 'opencode') return withV1Endpoint(root)
  if (platform === 'antigravity' && client !== 'codex') return `${root}/antigravity`
  return root
}

export function resolveCcSwitchImportConfig(
  platform: GroupPlatform | undefined | null,
  clientType: CcSwitchClientType,
  baseUrl: string
): CcSwitchImportConfig {
  switch (platform || 'anthropic') {
    case 'antigravity':
      return {
        app: clientType === 'gemini' ? 'gemini' : 'claude',
        endpoint: `${baseUrl.replace(/\/+$/, '')}/antigravity`
      }
    case 'openai':
      return {
        app: 'codex',
        // CC Switch's Codex provider appends the OpenAI-compatible path itself.
        // Passing /v1 here can make the client request /v1/v1/....
        endpoint: withoutTrailingSlashes(baseUrl),
        model: OPENAI_CC_SWITCH_CODEX_MODEL
      }
    case 'gemini':
      return {
        app: 'gemini',
        endpoint: baseUrl
      }
    case 'grok':
      return {
        app: 'grokbuild',
        endpoint: withV1Endpoint(baseUrl),
        model: GROK_CC_SWITCH_MODEL
      }
    default:
      return {
        app: 'claude',
        endpoint: baseUrl
      }
  }
}

export function buildCcSwitchImportDeeplink(input: CcSwitchImportDeeplinkInput): string {
  const config: CcSwitchImportConfig = input.model
    ? {
        app: input.clientType,
        endpoint: ccSwitchClientEndpoint(input.baseUrl, input.platform ?? 'anthropic', input.clientType)
      }
    : resolveCcSwitchImportConfig(input.platform, input.clientType, input.baseUrl)
  const model = input.model ?? config.model
  const entries: [string, string][] = [
    ['resource', 'provider'],
    ['app', config.app],
    ['name', input.providerName],
    ['homepage', input.baseUrl],
    ['endpoint', config.endpoint],
    ['apiKey', input.apiKey],
    ['configFormat', 'json'],
    ['usageEnabled', 'true'],
    ['usageScript', btoa(input.usageScript)],
    ['usageAutoInterval', '30']
  ]

  if (input.model) {
    entries.push(['apiFormat', {
      claude: 'anthropic', codex: 'openai_responses', gemini: 'gemini_native',
      grokbuild: 'openai_responses', opencode: 'openai_chat'
    }[config.app]])
    // Keep usage lookups on the gateway root even for dedicated client endpoints.
    entries.push(['usageBaseUrl', withoutTrailingSlashes(input.baseUrl)])
    if (config.app === 'claude') {
      entries.push(['haikuModel', input.model], ['sonnetModel', input.model], ['opusModel', input.model])
    }
  }

  if (model) {
    entries.push(['model', model])
  }

  if (config.app === 'codex') {
    // CC Switch's embedded-config import preserves provider auth and headers.
    // It deliberately leaves global [features] settings to the user.
    const codexConfig = `model_provider = "yuyiapi"
model = ${JSON.stringify(model)}
web_search = "live"

[model_providers.yuyiapi]
name = "YuYiAPI"
base_url = ${JSON.stringify(config.endpoint)}
wire_api = "responses"
${buildCodexApiKeyAuthConfig(input.apiKey)}
`
    const payload = JSON.stringify({ config: codexConfig })
    const bytes = new TextEncoder().encode(payload)
    entries.push(['config', btoa(Array.from(bytes, (byte) => String.fromCharCode(byte)).join(''))])
  }

  return `ccswitch://v1/import?${new URLSearchParams(entries).toString()}`
}
