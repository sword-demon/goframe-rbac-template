export class ApiError extends Error {
  code: string
  status?: number
  /** The response body, when the failure carries one (row errors, ...). */
  data?: unknown

  constructor(code: string, message: string, status?: number, data?: unknown) {
    super(message)
    this.code = code
    this.status = status
    this.data = data
  }
}
