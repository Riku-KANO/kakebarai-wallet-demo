'use client';

import { useState } from 'react';
import { apiClient, Payment } from '@/lib/api';

export default function PaymentsPage() {
  const [payments, setPayments] = useState<Payment[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [paymentForm, setPaymentForm] = useState({
    wallet_id: '',
    merchant_id: '',
    amount: '',
    description: '',
  });

  const handleCreatePayment = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError(null);

    try {
      const idempotencyKey = `payment-${Date.now()}-${Math.random().toString(36).substring(7)}`;
      const referenceId = `ref-${Date.now()}`;

      const payment = await apiClient.createPayment({
        wallet_id: paymentForm.wallet_id,
        merchant_id: paymentForm.merchant_id,
        amount: parseFloat(paymentForm.amount),
        idempotency_key: idempotencyKey,
        reference_id: referenceId,
        description: paymentForm.description,
      });
      setPayments([payment, ...payments]);
      setPaymentForm({ wallet_id: '', merchant_id: '', amount: '', description: '' });
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create payment');
    } finally {
      setLoading(false);
    }
  };

  const formatCurrency = (amount: number) => {
    return new Intl.NumberFormat('ja-JP', {
      style: 'currency',
      currency: 'JPY',
    }).format(amount);
  };

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleString('ja-JP');
  };

  return (
    <div className="container mx-auto p-4">
      <h1 className="text-3xl font-bold mb-6">Payment Processing</h1>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-xl font-semibold mb-4">Create Payment</h2>
          <form onSubmit={handleCreatePayment}>
            <div className="mb-4">
              <label htmlFor="wallet_id" className="block text-sm font-medium text-gray-700 mb-1">
                Wallet ID
              </label>
              <input
                type="text"
                id="wallet_id"
                value={paymentForm.wallet_id}
                onChange={(e) => setPaymentForm({ ...paymentForm, wallet_id: e.target.value })}
                className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                placeholder="Enter wallet ID"
                required
              />
            </div>
            <div className="mb-4">
              <label htmlFor="merchant_id" className="block text-sm font-medium text-gray-700 mb-1">
                Merchant ID
              </label>
              <input
                type="text"
                id="merchant_id"
                value={paymentForm.merchant_id}
                onChange={(e) => setPaymentForm({ ...paymentForm, merchant_id: e.target.value })}
                className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                placeholder="Enter merchant ID"
                required
              />
            </div>
            <div className="mb-4">
              <label htmlFor="amount" className="block text-sm font-medium text-gray-700 mb-1">
                Amount (JPY)
              </label>
              <input
                type="number"
                id="amount"
                value={paymentForm.amount}
                onChange={(e) => setPaymentForm({ ...paymentForm, amount: e.target.value })}
                className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                min="1"
                required
              />
            </div>
            <div className="mb-4">
              <label htmlFor="description" className="block text-sm font-medium text-gray-700 mb-1">
                Description
              </label>
              <textarea
                id="description"
                value={paymentForm.description}
                onChange={(e) => setPaymentForm({ ...paymentForm, description: e.target.value })}
                className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                rows={3}
                placeholder="Payment description"
                required
              />
            </div>
            <button
              type="submit"
              disabled={loading}
              className="w-full bg-blue-600 text-white py-2 px-4 rounded-md hover:bg-blue-700 disabled:bg-gray-400"
            >
              {loading ? 'Processing...' : 'Process Payment'}
            </button>
          </form>
        </div>

        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-xl font-semibold mb-4">Payment Information</h2>
          <div className="space-y-3 text-sm text-gray-600">
            <div className="p-3 bg-blue-50 border border-blue-200 rounded">
              <h3 className="font-semibold text-blue-900 mb-2">How Payments Work</h3>
              <ol className="list-decimal list-inside space-y-1">
                <li>Enter the wallet ID of the customer making the payment</li>
                <li>Specify the merchant receiving the payment</li>
                <li>Enter the payment amount in JPY</li>
                <li>Add a description for reference</li>
              </ol>
            </div>
            <div className="p-3 bg-green-50 border border-green-200 rounded">
              <h3 className="font-semibold text-green-900 mb-2">Automatic Processing</h3>
              <ul className="list-disc list-inside space-y-1">
                <li>Merchant fees are automatically calculated</li>
                <li>Platform fees are deducted from the transaction</li>
                <li>Double-entry bookkeeping is maintained</li>
                <li>Idempotency prevents duplicate charges</li>
              </ul>
            </div>
          </div>
        </div>
      </div>

      {error && (
        <div className="mt-4 bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded">
          {error}
        </div>
      )}

      <div className="mt-8 bg-white rounded-lg shadow p-6">
        <h2 className="text-xl font-semibold mb-4">Recent Payments</h2>
        {payments.length > 0 ? (
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-gray-200">
              <thead className="bg-gray-50">
                <tr>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Payment ID
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Wallet ID
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Merchant ID
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Amount
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Status
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Created At
                  </th>
                </tr>
              </thead>
              <tbody className="bg-white divide-y divide-gray-200">
                {payments.map((payment) => (
                  <tr key={payment.id}>
                    <td className="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
                      {payment.id.slice(0, 8)}...
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                      {payment.wallet_id.slice(0, 8)}...
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                      {payment.merchant_id}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                      {formatCurrency(payment.amount)}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                      <span
                        className={`px-2 py-1 rounded text-xs ${
                          payment.status === 'COMPLETED'
                            ? 'bg-green-100 text-green-800'
                            : payment.status === 'FAILED'
                            ? 'bg-red-100 text-red-800'
                            : payment.status === 'REFUNDED'
                            ? 'bg-purple-100 text-purple-800'
                            : 'bg-yellow-100 text-yellow-800'
                        }`}
                      >
                        {payment.status}
                      </span>
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                      {formatDate(payment.created_at)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <p className="text-gray-500">No payments processed yet</p>
        )}
      </div>
    </div>
  );
}