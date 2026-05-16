import { Component, type ErrorInfo, type ReactNode } from 'react';

interface Props {
    children: ReactNode;
}

interface State {
    error: Error | null;
}

export class ErrorBoundary extends Component<Props, State> {
    state: State = { error: null };

    static getDerivedStateFromError(error: Error): State {
        return { error };
    }

    componentDidCatch(error: Error, info: ErrorInfo) {
        // В проде здесь был бы вызов Sentry / другого error tracker.
        console.error('UI error caught:', error, info);
    }

    handleReset = () => {
        this.setState({ error: null });
    };

    render() {
        if (this.state.error) {
            return (
                <div className="card" role="alert">
                    <h2>Something went wrong</h2>
                    <p className="error">{this.state.error.message}</p>
                    <button type="button" onClick={this.handleReset}>
                        Try again
                    </button>
                </div>
            );
        }
        return this.props.children;
    }
}