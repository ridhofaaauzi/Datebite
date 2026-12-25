import { Component, type ErrorInfo, type ReactNode } from "react";

interface Props {
  children: ReactNode;
}

interface State {
  hasError: boolean;
}

export class ErrorBoundary extends Component<Props, State> {
  state: State = { hasError: false };

  static getDerivedStateFromError(): State {
    return { hasError: true };
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error("Uncaught UI error:", error, info);
  }

  render() {
    if (this.state.hasError) {
      return (
        <div className="flex min-h-screen flex-col items-center justify-center gap-3 p-6 text-center">
          <h1 className="text-xl font-bold">Ups, terjadi kesalahan</h1>
          <p className="text-sm text-[#7C6A63]">
            Silakan muat ulang halaman untuk mencoba kembali.
          </p>
          <button
            type="button"
            onClick={() => window.location.reload()}
            className="rounded-xl bg-[#FF6B4A] px-4 py-2 text-sm font-semibold text-white"
          >
            Muat Ulang
          </button>
        </div>
      );
    }

    return this.props.children;
  }
}
