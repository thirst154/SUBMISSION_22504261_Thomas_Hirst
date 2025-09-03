import { useState, useEffect } from "react";
import { useParams, Link } from "react-router-dom";

function UserPosts() {
  const [posts, setPosts] = useState([]);
  const [user, setUser] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const { id } = useParams();

  useEffect(() => {
    const fetchData = async () => {
      try {
        // Fetch user data
        const userResponse = await fetch(`http://localhost:8080/users/${id}`);
        const userData = await userResponse.json();

        if (userResponse.ok) {
          setUser(userData);
        } else {
          setError(userData.message || "Failed to load user");
          setLoading(false);
          return;
        }

        // Fetch user's posts
        const postsResponse = await fetch(
          `http://localhost:8080/users/${id}/posts`
        );
        const postsData = await postsResponse.json();

        if (postsResponse.ok) {
          setPosts(postsData);
        } else {
          setError(postsData.message || "Failed to load posts");
        }
      } catch (err) {
        console.log(err);

        setError("An error occurred while loading the data");
      } finally {
        setLoading(false);
      }
    };

    fetchData();
  }, [id]);

  if (loading) return <div className="container">Loading...</div>;
  if (error) return <div className="container error">{error}</div>;

  return (
    <div className="container">
      <h1>{user?.username}'s Posts</h1>
      {posts.length === 0 ? (
        <p>No posts yet.</p>
      ) : (
        <div className="posts-list">
          {posts.map((post) => (
            <div key={post.id} className="card">
              <h2>
                <Link to={`/posts/${post.id}`}>{post.title}</Link>
              </h2>
              <p>{post.content.substring(0, 200)}...</p>
              <div className="post-meta">
                <span>{new Date(post.created_at).toLocaleDateString()}</span>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

export default UserPosts;
