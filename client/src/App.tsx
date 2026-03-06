import { Routes, Route } from "react-router";
import CreatePoll from "./pages/CreatePoll";
import Vote from "./pages/Vote";
import Results from "./pages/Results";
import NotFound from "./pages/NotFound";

export default function App() {
  return (
    <div className="container">
      <header>
        <a href="/" className="logo">
          Quick Poll
        </a>
      </header>
      <main>
        <Routes>
          <Route path="/" element={<CreatePoll />} />
          <Route path="/poll/:slug" element={<Vote />} />
          <Route path="/poll/:slug/results" element={<Results />} />
          <Route path="*" element={<NotFound />} />
        </Routes>
      </main>
    </div>
  );
}
