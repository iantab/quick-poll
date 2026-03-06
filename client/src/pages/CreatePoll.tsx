import { useState } from "react";
import type { FormEvent } from "react";
import { Link } from "react-router";
import { createPoll } from "../api";

export default function CreatePoll() {
  const [question, setQuestion] = useState("");
  const [options, setOptions] = useState(["", ""]);
  const [createdSlug, setCreatedSlug] = useState<string | null>(null);
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [copied, setCopied] = useState(false);

  function addOption() {
    if (options.length < 20) setOptions([...options, ""]);
  }

  function removeOption(index: number) {
    if (options.length > 2) setOptions(options.filter((_, i) => i !== index));
  }

  function updateOption(index: number, value: string) {
    const next = [...options];
    next[index] = value;
    setOptions(next);
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");

    const trimmedQuestion = question.trim();
    const trimmedOptions = options.map((o) => o.trim()).filter(Boolean);

    if (!trimmedQuestion) {
      setError("Question is required.");
      return;
    }
    if (trimmedOptions.length < 2) {
      setError("At least 2 non-empty options are required.");
      return;
    }

    setSubmitting(true);
    try {
      const poll = await createPoll(trimmedQuestion, trimmedOptions);
      setCreatedSlug(poll.slug);
    } catch {
      setError("Failed to create poll. Please try again.");
    } finally {
      setSubmitting(false);
    }
  }

  if (createdSlug) {
    const pollUrl = `${window.location.origin}/poll/${createdSlug}`;
    return (
      <div className="card success-card">
        <h2>Poll Created!</h2>
        <p>Share this link:</p>
        <div className="share-url">
          <code>{pollUrl}</code>
          <button
            onClick={() => {
              navigator.clipboard.writeText(pollUrl);
              setCopied(true);
              setTimeout(() => setCopied(false), 2000);
            }}
          >
            {copied ? "Copied!" : "Copy"}
          </button>
        </div>
        <Link to={`/poll/${createdSlug}`} className="btn">
          Go to Poll
        </Link>
      </div>
    );
  }

  return (
    <form onSubmit={handleSubmit} className="card create-form">
      <h2>Create a Poll</h2>

      <label htmlFor="question">Question</label>
      <input
        id="question"
        type="text"
        value={question}
        onChange={(e) => setQuestion(e.target.value)}
        placeholder="What do you want to ask?"
        autoFocus
      />

      <fieldset>
        <legend>Options</legend>
        {options.map((opt, i) => (
          <div key={i} className="option-row">
            <input
              type="text"
              value={opt}
              onChange={(e) => updateOption(i, e.target.value)}
              placeholder={`Option ${i + 1}`}
            />
            {options.length > 2 && (
              <button
                type="button"
                className="btn-icon"
                onClick={() => removeOption(i)}
              >
                &times;
              </button>
            )}
          </div>
        ))}
        {options.length < 20 && (
          <button
            type="button"
            className="btn btn-secondary"
            onClick={addOption}
          >
            + Add Option
          </button>
        )}
      </fieldset>

      {error && <p className="error">{error}</p>}

      <button type="submit" className="btn" disabled={submitting}>
        {submitting ? "Creating..." : "Create Poll"}
      </button>
    </form>
  );
}
