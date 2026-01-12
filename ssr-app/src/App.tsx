import { useState, useEffect } from 'react';
import { Home, Server, Zap, Users } from 'lucide-react';
import './App.css';

interface Post {
  id: number;
  title: string;
  content: string;
  excerpt: string;
  link: string;
  date: string;
  modified: string;
  author: number;
  categories: number[];
  tags: number[];
}

function App() {
  const [posts, setPosts] = useState<Post[]>([]);
  const [loading, setLoading] = useState(false);
  const [count, setCount] = useState(0);

  // Fetch posts from WordPress API on client-side hydration
  useEffect(() => {
    if (posts.length === 0) {
      setLoading(true);
      fetch('/api/wordpress/posts?per_page=6')
        .then(res => res.json())
        .then(data => {
          setPosts(data.posts || []);
          setLoading(false);
        })
        .catch(err => {
          console.error('Failed to fetch WordPress posts:', err);
          setLoading(false);
        });
    }
  }, []);

  const features = [
    {
      icon: <Server className="w-8 h-8" />,
      title: 'Server-Side Rendering',
      description: 'Fast initial page load with SEO-friendly content',
    },
    {
      icon: <Zap className="w-8 h-8" />,
      title: 'High Performance',
      description: 'Built on Fluxor runtime for maximum throughput',
    },
    {
      icon: <Users className="w-8 h-8" />,
      title: 'Event-Driven',
      description: 'Reactive architecture for scalable applications',
    },
  ];

  return (
    <div className="app">
      <header className="header">
        <div className="container">
          <div className="logo">
            <Home className="w-6 h-6" />
            <h1>Fluxor SSR App</h1>
          </div>
          <nav>
            <a href="/">Home</a>
            <a href="/posts">Posts</a>
            <a href="/about">About</a>
          </nav>
        </div>
      </header>

      <main className="main">
        <section className="hero">
          <div className="container">
            <h2>Welcome to Fluxor SSR</h2>
            <p>Server-Side Rendered React Application</p>
            <div className="counter">
              <button onClick={() => setCount(count + 1)}>
                Count: {count}
              </button>
            </div>
          </div>
        </section>

        <section className="features">
          <div className="container">
            <h2>Features</h2>
            <div className="features-grid">
              {features.map((feature, idx) => (
                <div key={idx} className="feature-card">
                  <div className="feature-icon">{feature.icon}</div>
                  <h3>{feature.title}</h3>
                  <p>{feature.description}</p>
                </div>
              ))}
            </div>
          </div>
        </section>

        <section className="posts">
          <div className="container">
            <h2>Latest Posts</h2>
            {loading ? (
              <div className="loading">Loading posts...</div>
            ) : posts.length > 0 ? (
              <div className="posts-grid">
                {posts.map(post => (
                  <article key={post.id} className="post-card">
                    <h3>
                      <a href={post.link} target="_blank" rel="noopener noreferrer" dangerouslySetInnerHTML={{ __html: post.title }} />
                    </h3>
                    <p className="post-meta">
                      {new Date(post.date).toLocaleDateString('en-US', { 
                        year: 'numeric', 
                        month: 'long', 
                        day: 'numeric' 
                      })}
                    </p>
                    <div 
                      className="post-content" 
                      dangerouslySetInnerHTML={{ __html: post.excerpt || post.content.substring(0, 200) + '...' }} 
                    />
                    <a href={post.link} target="_blank" rel="noopener noreferrer" className="read-more">
                      Read more →
                    </a>
                  </article>
                ))}
              </div>
            ) : (
              <div className="no-posts">
                <p>No WordPress posts available. Make sure WordPress URL is configured.</p>
              </div>
            )}
          </div>
        </section>
      </main>

      <footer className="footer">
        <div className="container">
          <p>&copy; 2024 Fluxor SSR App. Built with React and Go.</p>
        </div>
      </footer>
    </div>
  );
}

export default App;
