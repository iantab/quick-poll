import { Link } from "react-router";

export default function NotFound() {
  return (
    <div className="card">
      <h2>404 - Page Not Found</h2>
      <p>The page you're looking for doesn't exist.</p>
      <Link to="/" className="btn">
        Go Home
      </Link>
    </div>
  );
}
