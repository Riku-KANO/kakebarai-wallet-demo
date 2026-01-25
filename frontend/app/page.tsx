export default function HomePage() {
  return (
    <div className="container mx-auto p-4 py-12">
      <div className="max-w-4xl mx-auto">
        <h1 className="text-5xl font-bold text-center mb-8 text-gray-800">
          Welcome to Kakebarai Wallet
        </h1>

        <div className="bg-white rounded-lg shadow-lg p-8 mb-8">
          <h2 className="text-2xl font-semibold mb-4 text-gray-700">
            Your Complete Payment Solution
          </h2>
          <p className="text-gray-600 mb-6">
            Kakebarai Wallet is a comprehensive payment system that enables Buy Now Pay Later (BNPL) functionality,
            seamless payment processing, and robust financial management for both customers and merchants.
          </p>

          <div className="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
            <div className="bg-blue-50 p-6 rounded-lg">
              <h3 className="text-lg font-semibold mb-2 text-blue-900">Wallet Management</h3>
              <p className="text-sm text-gray-700">
                Create and manage digital wallets with multi-currency support and real-time balance tracking.
              </p>
            </div>

            <div className="bg-green-50 p-6 rounded-lg">
              <h3 className="text-lg font-semibold mb-2 text-green-900">Flexible Charging</h3>
              <p className="text-sm text-gray-700">
                Support multiple payment methods including bank transfers, credit cards, and convenience stores.
              </p>
            </div>

            <div className="bg-purple-50 p-6 rounded-lg">
              <h3 className="text-lg font-semibold mb-2 text-purple-900">Secure Payments</h3>
              <p className="text-sm text-gray-700">
                Process payments with idempotency protection and comprehensive double-entry bookkeeping.
              </p>
            </div>
          </div>
        </div>

        <div className="bg-white rounded-lg shadow-lg p-8">
          <h2 className="text-2xl font-semibold mb-4 text-gray-700">
            Key Features
          </h2>

          <div className="space-y-4">
            <div className="flex items-start">
              <svg className="w-6 h-6 text-green-500 mt-1 mr-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M5 13l4 4L19 7"></path>
              </svg>
              <div>
                <h4 className="font-semibold text-gray-800">Double-Entry Bookkeeping</h4>
                <p className="text-sm text-gray-600">Every transaction is recorded with complete audit trails for reconciliation</p>
              </div>
            </div>

            <div className="flex items-start">
              <svg className="w-6 h-6 text-green-500 mt-1 mr-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M5 13l4 4L19 7"></path>
              </svg>
              <div>
                <h4 className="font-semibold text-gray-800">Idempotency Protection</h4>
                <p className="text-sm text-gray-600">Prevents duplicate transactions with unique idempotency keys</p>
              </div>
            </div>

            <div className="flex items-start">
              <svg className="w-6 h-6 text-green-500 mt-1 mr-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M5 13l4 4L19 7"></path>
              </svg>
              <div>
                <h4 className="font-semibold text-gray-800">Webhook Integration</h4>
                <p className="text-sm text-gray-600">Real-time event notifications with deduplication and retry logic</p>
              </div>
            </div>

            <div className="flex items-start">
              <svg className="w-6 h-6 text-green-500 mt-1 mr-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M5 13l4 4L19 7"></path>
              </svg>
              <div>
                <h4 className="font-semibold text-gray-800">Automated Reconciliation</h4>
                <p className="text-sm text-gray-600">Daily batch processing for settlement and payout management</p>
              </div>
            </div>

            <div className="flex items-start">
              <svg className="w-6 h-6 text-green-500 mt-1 mr-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M5 13l4 4L19 7"></path>
              </svg>
              <div>
                <h4 className="font-semibold text-gray-800">Refund Support</h4>
                <p className="text-sm text-gray-600">Full and partial refund capabilities with automatic fee adjustments</p>
              </div>
            </div>
          </div>
        </div>

        <div className="mt-8 text-center">
          <p className="text-gray-600">
            Get started by creating a wallet and exploring the various features of the system.
          </p>
        </div>
      </div>
    </div>
  );
}