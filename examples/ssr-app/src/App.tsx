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
import AboutPage from './pages/AboutPage';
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
  // SEO update only on client (useEffect runs after render)
  useEffect(() => {
    if (typeof window !== 'undefined') {
      updateMetaTags({
        title: 'Fluxor SSR - Enterprise Event-Driven Runtime',
        description: 'High-performance server-side rendered React application built with Fluxor runtime engine and WordPress integration.',
        url: window.location.origin,
      });
    }
  }, []);

  // Routes must be directly under StaticRouter/BrowserRouter
  // ErrorBoundary wraps at a higher level (in entry-client.tsx)
  // Note: Route order matters - more specific routes first
  return (
    <Routes>
      <Route path="/post/:id" element={<PostDetail />} />
      <Route path="/posts" element={<PostsPage />} />
      <Route path="/about" element={<AboutPage />} />
      <Route path="/" element={<HomePage />} />
      {/* Fallback for unmatched routes */}
      <Route path="*" element={<div className="app"><div className="container"><h1>404 - Page Not Found</h1></div></div>} />
    </Routes>
  );
}

function HomePage() {
  const [posts, setPosts] = useState<Post[]>([]);
  const [loading, setLoading] = useState(false);

  // Fetch posts from WordPress API on client-side hydration
  useEffect(() => {
    if (posts.length === 0) {
      setLoading(true);
      console.log('[HomePage] Fetching posts from /api/wordpress/posts?per_page=6');
      fetch('/api/wordpress/posts?per_page=6')
        .then(res => {
          console.log('[HomePage] Response status:', res.status, res.statusText);
          if (!res.ok) {
            throw new Error(`HTTP error! status: ${res.status} ${res.statusText}`);
          }
          return res.json();
        })
        .then(data => {
          console.log('[HomePage] Received data:', data);
          console.log('[HomePage] Data.posts:', data.posts);
          console.log('[HomePage] Data type:', typeof data);
          console.log('[HomePage] Data keys:', Object.keys(data || {}));
          
          // Handle both {posts: [...]} and direct array response
          const postsArray = data.posts || (Array.isArray(data) ? data : []);
          console.log('[HomePage] Posts array length:', postsArray.length);
          
          // Normalize posts data format and ensure unique IDs
          const normalizedPosts = postsArray
            .map((post: any, index: number) => {
              const normalized = {
                ...post,
                id: post.id || post.ID || (index + 1000), // Ensure id is never 0 or undefined, use index+1000 as fallback
                title: post.title?.rendered || post.title || 'Untitled',
                content: post.content?.rendered || post.content || '',
                excerpt: post.excerpt?.rendered || post.excerpt || '',
                date: post.date || post.Date || post.modified || post.Modified || new Date().toISOString(),
                link: post.link || post.Link || '',
                modified: post.modified || post.Modified || post.date || post.Date || new Date().toISOString(),
                author: post.author || post.Author || 0,
                categories: post.categories || post.Categories || [],
                tags: post.tags || post.Tags || [],
              };
              console.log('[HomePage] Normalized post:', normalized.id, normalized.title);
              return normalized;
            })
            .filter((post: any) => post.id > 0); // Filter out invalid posts
          
          console.log('[HomePage] Setting posts:', normalizedPosts.length);
          setPosts(normalizedPosts);
          setLoading(false);
        })
        .catch(err => {
          console.error('[HomePage] Failed to fetch WordPress posts:', err);
          console.error('[HomePage] Error details:', err.message, err.stack);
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
                  <div key={`post-${post.id}-${idx}`} style={{ animationDelay: `${idx * 0.1}s` }}>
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
