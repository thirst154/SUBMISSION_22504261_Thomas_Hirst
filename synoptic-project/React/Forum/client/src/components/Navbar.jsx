import { Link } from "react-router-dom";

function Navbar({ isAuthenticated, user }) {
  const handleLogout = () => {
    localStorage.removeItem("token");
    window.location.href = "/login";
  };

  return (
    <nav className="navbar">
      <div className="container">
        <div className="navbar-content">
          <Link to="/" className="navbar-brand">
            Forum
          </Link>
          <div className="navbar-links">
            {isAuthenticated ? (
              <>
                <Link to="/posts/create" className="btn btn-secondary">
                  Create Post
                </Link>
                <Link to="/profile" className="btn btn-secondary">
                  Profile
                </Link>
                <button onClick={handleLogout} className="btn btn-secondary">
                  Logout
                </button>
              </>
            ) : (
              <>
                <Link to="/login" className="btn btn-secondary">
                  Login
                </Link>
                <Link to="/register" className="btn btn-primary">
                  Register
                </Link>
              </>
            )}
          </div>
        </div>
      </div>
    </nav>
  );
}

export default Navbar;
