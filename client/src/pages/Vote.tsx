import { useEffect, useState } from "react";
import { useParams, useNavigate, Link } from "react-router";
import { getPoll, castVote, ApiError } from "../api";
import type { PollResponse } from "../api";

export default function Vote() {
  const { slug } = useParams<{ slug: string }>();
  const navigate = useNavigate();
  const [poll, setPoll] = useState<PollResponse | null>(null);
  const [selected, setSelected] = useState<number | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");
  const [notFound, setNotFound] = useState(false);

  useEffect(() => {
    if (!slug) return;
    getPoll(slug)
      .then(setPoll)
      .catch((err) => {
        if (err instanceof ApiError && err.status === 404) {
          setNotFound(true);
        } else {
          setError("Failed to load poll.");
        }
      });
  }, [slug]);

  async function handleVote() {
    if (!slug || selected === null) return;
    setSubmitting(true);
    setError("");
    try {
      await castVote(slug, selected);
      navigate(`/poll/${slug}/results`);
    } catch (err) {
      if (err instanceof ApiError && err.status === 409) {
        navigate(`/poll/${slug}/results`);
      } else {
        setError("Failed to submit vote.");
        setSubmitting(false);
      }
    }
  }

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

  if (error && !poll) {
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

  if (!poll) {
    return (
      <div className="card">
        <p>Loading...</p>
      </div>
    );
  }

  return (
    <div className="card vote-card">
      <h2>{poll.question}</h2>

      <div className="vote-options">
        {poll.options.map((opt) => (
          <label
            key={opt.id}
            className={`vote-option${selected === opt.id ? " selected" : ""}`}
          >
            <input
              type="radio"
              name="vote"
              value={opt.id}
              checked={selected === opt.id}
              onChange={() => setSelected(opt.id)}
            />
            <span>{opt.text}</span>
          </label>
        ))}
      </div>

      {error && <p className="error">{error}</p>}

      <button
        className="btn"
        onClick={handleVote}
        disabled={selected === null || submitting}
      >
        {submitting ? "Voting..." : "Vote"}
      </button>

      <Link to={`/poll/${slug}/results`} className="link-subtle">
        View results without voting
      </Link>
    </div>
  );
}
