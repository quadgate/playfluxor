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
    console.log(`[PostDetail] Fetching post ID: ${id}`);
    fetch(`/api/wordpress/posts/${id}`)
      .then(res => {
        console.log(`[PostDetail] Response status: ${res.status} ${res.statusText}`);
        if (!res.ok) {
          throw new Error(`Failed to fetch post: ${res.status} ${res.statusText}`);
        }
        return res.json();
      })
      .then(data => {
        console.log('[PostDetail] Received data:', data);
        console.log('[PostDetail] Data keys:', Object.keys(data || {}));
        
        // Normalize data format (handle both WordPress API format and our API format)
        const normalizedPost = {
          ...data,
          id: data.id || data.ID || parseInt(id || '0'),
          title: data.title?.rendered || data.title || '',
          content: data.content?.rendered || data.content || '',
          excerpt: data.excerpt?.rendered || data.excerpt || '',
          date: data.date || data.Date || new Date().toISOString(),
          modified: data.modified || data.Modified || data.date || data.Date || new Date().toISOString(),
          link: data.link || data.Link || '',
          author: data.author || data.Author || 0,
          categories: data.categories || data.Categories || [],
          tags: data.tags || data.Tags || [],
        };
        
        console.log('[PostDetail] Normalized post:', normalizedPost.id, normalizedPost.title);
        setPost(normalizedPost);
        setLoading(false);
        
        // Update SEO meta tags (client-side only)
        if (typeof window !== 'undefined') {
          const title = normalizedPost.title || 'Post';
          const excerpt = normalizedPost.excerpt || normalizedPost.content || '';
          const excerptText = typeof excerpt === 'string' ? excerpt : '';
          const cleanExcerpt = excerptText.replace(/<[^>]*>/g, '').trim();
          const description = cleanExcerpt ? cleanExcerpt.substring(0, 160) : 'Post content';
          
          updateMetaTags({
            title,
            description,
            url: window.location.href,
            type: 'article',
          });
        }
      })
      .catch(err => {
        console.error('[PostDetail] Failed to fetch WordPress post:', err);
        console.error('[PostDetail] Error details:', err.message, err.stack);
        
        // Provide more specific error messages
        let errorMessage = 'Failed to load post';
        if (err.message.includes('404') || err.message.includes('Not Found')) {
          errorMessage = `Post with ID ${id} not found`;
        } else if (err.message.includes('500') || err.message.includes('Internal Server Error')) {
          errorMessage = 'Server error. Please try again later.';
        } else if (err.message.includes('Failed to fetch')) {
          errorMessage = 'Cannot connect to server. Please check your connection.';
        } else {
          errorMessage = err.message || 'Failed to load post';
        }
        
        setError(errorMessage);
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

  // Safely parse dates with fallback
  let formattedDate = 'Invalid Date';
  let formattedModified = 'Invalid Date';
  try {
    if (post.date) {
      const date = new Date(post.date);
      if (!isNaN(date.getTime())) {
        formattedDate = date.toLocaleDateString('en-US', {
          year: 'numeric',
          month: 'long',
          day: 'numeric'
        });
      }
    }
    if (post.modified) {
      const modified = new Date(post.modified);
      if (!isNaN(modified.getTime())) {
        formattedModified = modified.toLocaleDateString('en-US', {
          year: 'numeric',
          month: 'long',
          day: 'numeric'
        });
      }
    }
  } catch (e) {
    console.error('[PostDetail] Date parsing error:', e);
  }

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
