import { useState, useEffect } from "react";
import { useParams, useNavigate } from "react-router-dom";

function PostDetail() {
  const [post, setPost] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const { id } = useParams();
  const navigate = useNavigate();

  useEffect(() => {
    const fetchPost = async () => {
      try {
        const response = await fetch(`http://localhost:8080/posts/${id}`);
        const data = await response.json();

        if (response.ok) {
          setPost(data);
        } else {
          setError(data.message || "Failed to load post");
        }
      } catch (err) {
        console.log(err);

        setError("An error occurred while loading the post");
      } finally {
        setLoading(false);
      }
    };

    fetchPost();
  }, [id]);

  const handleDelete = async () => {
    try {
      const token = localStorage.getItem("token");
      const response = await fetch(`http://localhost:8080/posts/${id}`, {
        method: "DELETE",
        headers: {
          Authorization: `Bearer ${token}`,
        },
      });

      if (response.ok) {
        navigate("/");
      } else {
        setError("Failed to delete post");
      }
    } catch (err) {
      console.log(err);

      setError("An error occurred while deleting the post");
    }
  };

  if (loading) return <div className="container">Loading...</div>;
  if (error) return <div className="container error">{error}</div>;
  if (!post) return <div className="container">Post not found</div>;

  return (
    <div className="container">
      <div className="card">
        <h1>{post.title}</h1>
        <div className="post-meta">
          <span>Posted by: {post.author?.username || "Anonymous"}</span>
          <span>•</span>
          <span>{new Date(post.created_at).toLocaleDateString()}</span>
        </div>
        <div className="post-content">
          <p>{post.content}</p>
        </div>
        {post.is_author && (
          <div className="post-actions">
            <button onClick={handleDelete} className="btn btn-secondary">
              Delete Post
            </button>
          </div>
        )}
      </div>
    </div>
  );
}

export default PostDetail;
