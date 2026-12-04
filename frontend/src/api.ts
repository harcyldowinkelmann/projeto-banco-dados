export type DataRecord = Record<string, unknown>
export interface Overview { ubs: number; supplies: number; lots: number; dispensations: number; updatedAt: string }
export interface Page { data: DataRecord[]; total: number; page: number; limit: number }
export interface Option { value: string | number; label: string }
export class ApiError extends Error {
  constructor(message: string, public fields: Record<string, string> = {}) { super(message) }
}
const baseURL = (import.meta.env.VITE_API_BASE_URL || '/api').replace(/\/$/, '')
async function request<T>(path: string, body?: DataRecord, method = body ? 'POST' : 'GET'): Promise<T> {
  let response: Response
  try {
    response = await fetch(`${baseURL}${path}`, {
      method, signal: AbortSignal.timeout(10000),
      headers: body ? { Accept: 'application/json', 'Content-Type': 'application/json' } : { Accept: 'application/json' },
      ...(body ? { body: JSON.stringify(body) } : {}),
    })
  } catch { throw new ApiError('Não foi possível conectar ao serviço. Tente novamente.') }
  let data: unknown
  try { data = await response.json() } catch { throw new ApiError('O serviço retornou uma resposta inválida.') }
  if (!response.ok) {
    const error = data as { error?: string; fields?: Record<string,string> }
    throw new ApiError(error?.error || 'Não foi possível concluir a operação.', error?.fields || {})
  }
  return data as T
}
export const fetchOverview = () => request<Overview>('/overview')
export const listRecords = (resource: string, q = '', page = 1) => request<Page>(`/${resource}?${new URLSearchParams({ q, page: String(page) })}`)
export const getRecord = (resource: string, id: string) => request<DataRecord>(`/${resource}/${encodeURIComponent(id)}`)
export const createRecord = (resource: string, body: DataRecord) => request<{ id: string | number; message: string }>(`/${resource}`, body)
export const updateRecord = (resource: string, id: string, body: DataRecord) => request<{ id: string | number; message: string }>(`/${resource}/${encodeURIComponent(id)}`, body, 'PUT')
export const deleteRecord = (resource: string, id: string) => request<{ message: string }>(`/${resource}/${encodeURIComponent(id)}`, undefined, 'DELETE')
export const getOptions = (resource: string, q = '', filters: Record<string, string> = {}) => request<{ data: Option[]; more: boolean }>(`/options/${resource}?${new URLSearchParams({ ...filters, q })}`)
