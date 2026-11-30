export interface ReferenceRow {
  id: number
  code: string
  name: string
  sort: number
  status: number
  remark: string
}

export interface ReferenceApi {
  list(params: Record<string, unknown>): Promise<{
    total: number
    list: ReferenceRow[]
  }>
  create(data: Record<string, unknown>): Promise<unknown>
  update(id: number, data: Record<string, unknown>): Promise<unknown>
  remove(id: number): Promise<unknown>
}
