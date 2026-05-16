import { PackSizeManager } from './components/PackSizeManager';
import { OrderCalculator } from './components/OrderCalculator';
import { ErrorBoundary } from './components/ErrorBoundary';

function App() {
    return (
        <main className="container">
            <h1>Order Packs Calculator</h1>
            <ErrorBoundary>
                <PackSizeManager />
            </ErrorBoundary>
            <ErrorBoundary>
                <OrderCalculator />
            </ErrorBoundary>
        </main>
    );
}

export default App;