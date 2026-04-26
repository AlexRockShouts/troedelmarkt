import { api } from './client'

export interface Address {
  id: string
  label?: string
  street: string
  city: string
  postal_code: string
  country: string
  is_default_shipping: boolean
  is_default_billing: boolean
  created_at: string
}

export const getAddresses = async (): Promise<Address[]> => {
  const res = await api.get<Address[]>('/addresses')
  return res
}

export const createAddress = async (addr: Omit<Address, 'id' | 'user_id' | 'created_at'>): Promise<void> => {
  await api.post('/addresses', addr)
}

export const updateAddress = async (id: string, addr: Omit<Address, 'id' | 'user_id' | 'created_at'>): Promise<void> => {
  await api.put(`/addresses/${id}`, addr)
}

export const deleteAddress = async (id: string): Promise<void> => {
  await api.del(`/addresses/${id}`)
}

export const setDefaultShipping = async (id: string): Promise<void> => {
  await api.put(`/addresses/${id}/default-shipping`, {})
}
