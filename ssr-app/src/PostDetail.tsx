import { useState, useEffect } from 'react';
import { useParams, Link } from 'react-router-dom';
import { ArrowLeft, Calendar, Clock } from 'lucide-react';
import { ErrorBoundary } from './components/ErrorBoundary';
import Header from './components/Header';
import Footer from './components/Footer';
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

export default function PostDetail() {
  const { id } = useParams<{ id: string }>();
  const [post, setPost] = useState<Post | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!id) {
      setError('Post ID is required');
      setLoading(false);
      return;
    }

    setLoading(true);
    fetch(`/api/wordpress/posts/${id}`)
      .then(res => {
        if (!res.ok) {
          throw new Error(`Failed to fetch post: ${res.statusText}`);
        }
        return res.json();
      })
      .then(data => {
        setPost(data);
        setLoading(false);
        
        // Update SEO meta tags
        const title = data.title?.rendered || 'Post';
        const excerpt = data.excerpt?.rendered || data.content?.rendered?.substring(0, 160) || '';
        const description = excerpt.replace(/<[^>]*>/g, '').substring(0, 160);
        
        updateMetaTags({
          title,
          description,
          url: window.location.href,
          type: 'article',
        });
      })
      .catch(err => {
        console.error('Failed to fetch WordPress post:', err);
        setError(err.message || 'Failed to load post');
        setLoading(false);
      });
  }, [id]);

  if (loading) {
    return (
      <div className="app">
        <Header />
        <main className="main">
          <div className="container">
            <div className="loading">Loading post...</div>
          </div>
        </main>
        <Footer />
      </div>
    );
  }

  if (error || !post) {
    return (
      <div className="app">
        <Header />
        <main className="main">
          <div className="container">
            <div className="no-posts">
              <p>{error || 'Post not found'}</p>
              <Link to="/" className="back-link">
                <ArrowLeft />
                Back to Home
              </Link>
            </div>
          </div>
        </main>
        <Footer />
      </div>
    );
  }

  const formattedDate = new Date(post.date).toLocaleDateString('en-US', {
    year: 'numeric',
    month: 'long',
    day: 'numeric'
  });

  const formattedModified = new Date(post.modified).toLocaleDateString('en-US', {
    year: 'numeric',
    month: 'long',
    day: 'numeric'
  });

  return (
    <ErrorBoundary>
      <div className="app">
        <Header />
        <main className="main">
          <article className="post-detail">
            <div className="container">
              <Link to="/" className="back-link">
                <ArrowLeft />
                Back to Home
              </Link>
              
              <header className="post-detail-header">
                <h1 dangerouslySetInnerHTML={{ __html: post.title }} />
                <div className="post-detail-meta">
                  <span>
                    <Calendar className="icon" />
                    Published: {formattedDate}
                  </span>
                  {post.modified !== post.date && (
                    <span>
                      <Clock className="icon" />
                      Updated: {formattedModified}
                    </span>
                  )}
                </div>
              </header>

              <div 
                className="post-detail-content" 
                dangerouslySetInnerHTML={{ __html: post.content }} 
              />
            </div>
          </article>
        </main>
        <Footer />
      </div>
    </ErrorBoundary>
  );
}
