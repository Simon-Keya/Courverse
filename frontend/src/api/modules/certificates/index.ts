import { apiClient } from "@/api/client";

export interface Eligibility {
  eligible: boolean;
  certificateMode: string;
  priceMinor: number;
  currency: string;
  completionId: string;
  courseId: string;
  courseTitle: string;
  hasValidCertificate: boolean;
  credentialId?: string;
  pendingOrderId?: string;
}

export interface CertificateItem {
  id: string;
  credentialId: string;
  courseId: string;
  courseTitle: string;
  status: string;
  issuedAt: string;
  learnerName?: string;
}

export interface IssueResult {
  paymentRequired?: boolean;
  provider?: string;
  reference?: string;
  checkoutUrl?: string;
  credentialId?: string;
  status?: string;
  alreadyIssued?: boolean;
  amountMinor?: number;
  currency?: string;
  checkoutRequestId?: string;
  customerMessage?: string;
}

export interface PaymentMethod { provider: "stripe" | "paystack"; label: string; primary: boolean; channels: string[] }
export interface PaymentMethodsResponse { countryCode: string; currency: string; certificateMode: string; priceMinor: number; eligible: boolean; hasValidCertificate: boolean; methods: PaymentMethod[]; countryRequired: boolean }

export const certificatesApi = {
  paymentMethods: async (courseId?: string): Promise<PaymentMethodsResponse> => {
    const { data } = await apiClient.get<PaymentMethodsResponse>(`/payments/methods${courseId ? `?courseId=${encodeURIComponent(courseId)}` : ""}`);
    return data;
  },
  updatePaymentCountry: async (countryCode: string): Promise<{ countryCode: string }> => {
    const { data } = await apiClient.patch("/auth/payment-country", { countryCode });
    return data;
  },
  mine: async (): Promise<CertificateItem[]> => {
    const { data } = await apiClient.get<{ certificates: CertificateItem[] }>(
      "/certificates/mine",
    );
    return data.certificates ?? [];
  },

  /** Compatibility name used by learner-facing query hooks. */
  myCertificates: async (): Promise<CertificateItem[]> => certificatesApi.mine(),

  eligibility: async (courseId: string): Promise<Eligibility> => {
    const { data } = await apiClient.get<Eligibility>(
      `/courses/${courseId}/certificate/eligibility`,
    );
    return data;
  },

  issueOrCheckout: async (courseId: string, provider?: "stripe" | "paystack"): Promise<IssueResult> => {
    const { data } = await apiClient.post<IssueResult>(
      `/courses/${courseId}/certificate`,
      { ...(provider ? { provider } : {}) },
    );
    return data;
  },

  revoke: async (credentialId: string, reason: string): Promise<{ credentialId: string; status: string; courseTitle: string; learnerName: string }> => {
    const { data } = await apiClient.post(`/staff/certificates/${encodeURIComponent(credentialId)}/revoke`, { reason });
    return data;
  },

  reissue: async (credentialId: string, reason: string): Promise<{ credentialId: string; status: string; courseTitle: string; learnerName: string; issuedAt: string; replacesCredentialId: string }> => {
    const { data } = await apiClient.post(`/staff/certificates/${encodeURIComponent(credentialId)}/reissue`, { reason });
    return data;
  },

  paystackStatus: async (reference: string): Promise<{ paymentStatus: string; orderStatus: string }> => {
    const { data } = await apiClient.get<{ paymentStatus: string; orderStatus: string }>(
      `/payments/paystack/${encodeURIComponent(reference)}/status`,
    );
    return data;
  },

  verify: async (credentialId: string) => {
    const { data } = await apiClient.get(
      `/certificates/verify/${encodeURIComponent(credentialId)}`,
    );
    return data as {
      credentialId: string;
      status: string;
      courseTitle: string;
      learnerName: string;
      issuedAt: string;
      valid: boolean;
    };
  },
};
