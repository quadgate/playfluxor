import { useState, useEffect } from 'react';
import { Routes, Route } from 'react-router-dom';
import { Server, Zap, Users } from 'lucide-react';
import { ErrorBoundary } from './components/ErrorBoundary';
import Header from './components/Header';
import Footer from './components/Footer';
import PostCard from './components/PostCard';
import LoadingSkeleton from './components/LoadingSkeleton';
import PostDetail from './PostDetail';
import PostsPage from './pages/PostsPage';
import { updateMetaTags } from './utils/seo';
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
  useEffect(() => {
    // Set default SEO
    updateMetaTags({
      title: 'Fluxor SSR - Enterprise Event-Driven Runtime',
      description: 'High-performance server-side rendered React application built with Fluxor runtime engine and WordPress integration.',
      url: window.location.origin,
    });
  }, []);

  return (
    <ErrorBoundary>
      <Routes>
        <Route path="/post/:id" element={<PostDetail />} />
        <Route path="/posts" element={<PostsPage />} />
        <Route path="/" element={<HomePage />} />
      </Routes>
    </ErrorBoundary>
  );
}

function HomePage() {
  const [posts, setPosts] = useState<Post[]>([]);
  const [loading, setLoading] = useState(false);

  // Fetch posts from WordPress API on client-side hydration
  useEffect(() => {
    if (posts.length === 0) {
      setLoading(true);
      fetch('/api/wordpress/posts?per_page=6')
        .then(res => {
          if (!res.ok) {
            throw new Error(`HTTP error! status: ${res.status}`);
          }
          return res.json();
        })
        .then(data => {
          setPosts(data.posts || []);
          setLoading(false);
        })
        .catch(err => {
          console.error('Failed to fetch WordPress posts:', err);
          setLoading(false);
          // Error is handled by UI showing "No posts available"
        });
    }
  }, [posts.length]);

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
      <Header />
      <main className="main">
        <section className="hero">
          <div className="container">
            <div className="hero-content">
              <h2>Welcome to Fluxor SSR</h2>
              <p>Enterprise-grade Server-Side Rendered React Application</p>
              <p className="hero-subtitle">
                Built with React, TypeScript, Go, and WordPress REST API
              </p>
            </div>
          </div>
        </section>

        <section className="features">
          <div className="container">
            <h2 className="section-title">Key Features</h2>
            <div className="features-grid">
              {features.map((feature, idx) => (
                <div key={idx} className="feature-card" style={{ animationDelay: `${idx * 0.1}s` }}>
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
            <h2 className="section-title">Latest Posts</h2>
            {loading ? (
              <LoadingSkeleton />
            ) : posts.length > 0 ? (
              <div className="posts-grid">
                {posts.map((post, idx) => (
                  <div key={post.id} style={{ animationDelay: `${idx * 0.1}s` }}>
                    <PostCard post={post} />
                  </div>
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
      <Footer />
    </div>
  );
}

export default App;
