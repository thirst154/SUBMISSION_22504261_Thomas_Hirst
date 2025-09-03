import { Link } from "react-router-dom";
import "./Home.css";

export default function Home() {
  return (
    <div className="home">
      <h1>Welcome to Todo App</h1>
      <p>A simple and efficient way to manage your tasks</p>
      <Link to="/todos" className="cta-button">
        Get Started
      </Link>
    </div>
  );
}
