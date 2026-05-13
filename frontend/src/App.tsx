import { PackSizeManager } from './components/PackSizeManager';
import { OrderCalculator } from './components/OrderCalculator';

function App() {
    return (
        <main className="container">
            <h1>Order Packs Calculator</h1>
            <PackSizeManager />
            <OrderCalculator />
        </main>
    );
}

export default App;