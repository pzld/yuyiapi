import { apiClient } from './client'
import type { PaginatedResponse } from '@/types'

export interface EnterpriseInquiryForm {
  company_name: string
  contact_method: string
  contact_name: string
  requirements: string
}

export interface EnterpriseInquiry extends EnterpriseInquiryForm {
  id: number
  created_at: string
}

export async function submitEnterpriseInquiry(form: EnterpriseInquiryForm): Promise<void> {
  await apiClient.post('/enterprise-inquiries', form)
}

export async function listEnterpriseInquiries(page: number, pageSize: number) {
  const { data } = await apiClient.get<PaginatedResponse<EnterpriseInquiry>>('/admin/enterprise-inquiries', {
    params: { page, page_size: pageSize },
  })
  return data
}
