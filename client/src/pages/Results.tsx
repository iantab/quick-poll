import { useEffect, useState } from "react";
import { useParams, Link } from "react-router";
import { getResults, ApiError } from "../api";
import type { ResultsResponse } from "../api";

export default function Results() {
  const { slug } = useParams<{ slug: string }>();
  const [results, setResults] = useState<ResultsResponse | null>(null);
  const [error, setError] = useState("");
  const [notFound, setNotFound] = useState(false);
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    if (!slug) return;
    getResults(slug)
      .then(setResults)
      .catch((err) => {
        if (err instanceof ApiError && err.status === 404) {
          setNotFound(true);
        } else {
          setError("Failed to load results.");
        }
      });
  }, [slug]);

  if (notFound) {
    return (
      <div className="card">
        <h2>Poll not found</h2>
        <p>This poll doesn't exist or may have been removed.</p>
        <Link to="/" className="btn">
          Create a Poll
        </Link>
      </div>
    );
  }

  if (error) {
    return (
      <div className="card">
        <h2>Error</h2>
        <p className="error">{error}</p>
        <Link to="/" className="btn">
          Go Home
        </Link>
      </div>
    );
  }

  if (!results) {
    return (
      <div className="card">
        <p>Loading...</p>
      </div>
    );
  }

  const maxVotes = Math.max(...results.options.map((o) => o.vote_count), 1);
  const pollUrl = `${window.location.origin}/poll/${slug}`;

  return (
    <div className="card results-card">
      <h2>{results.question}</h2>
      <p className="total-votes">
        {results.total_votes} total vote{results.total_votes !== 1 ? "s" : ""}
      </p>

      <div className="bar-chart">
        {results.options.map((opt) => {
          const pct =
            results.total_votes > 0
              ? Math.round((opt.vote_count / results.total_votes) * 100)
              : 0;
          const barWidth = (opt.vote_count / maxVotes) * 100;

          return (
            <div key={opt.id} className="bar-row">
              <span className="bar-label">{opt.text}</span>
              <div className="bar-track">
                <div className="bar-fill" style={{ width: `${barWidth}%` }} />
              </div>
              <span className="bar-value">
                {opt.vote_count} ({pct}%)
              </span>
            </div>
          );
        })}
      </div>

      <div className="results-actions">
        <button
          className="btn btn-secondary"
          onClick={() => {
            navigator.clipboard.writeText(pollUrl);
            setCopied(true);
            setTimeout(() => setCopied(false), 2000);
          }}
        >
          {copied ? "Copied!" : "Copy Poll Link"}
        </button>
        <Link to="/" className="btn">
          Create New Poll
        </Link>
      </div>
    </div>
  );
}
