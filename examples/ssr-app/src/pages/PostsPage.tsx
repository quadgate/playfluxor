import { useState, useEffect } from 'react';
import { ErrorBoundary } from '../components/ErrorBoundary';
import Header from '../components/Header';
import Footer from '../components/Footer';
import PostCard from '../components/PostCard';
import LoadingSkeleton from '../components/LoadingSkeleton';
import { updateMetaTags } from '../utils/seo';
import './PostsPage.css';

interface Post {
  id: number;
  title: string;
  content: string;
  excerpt: string;
  date: string;
  modified: string;
  author: number;
  categories: number[];
  tags: number[];
}

export default function PostsPage() {
  const [posts, setPosts] = useState<Post[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [totalPosts, setTotalPosts] = useState(0);
  const perPage = 12;

  useEffect(() => {
    // Update SEO (client-side only)
    if (typeof window !== 'undefined') {
      updateMetaTags({
        title: 'All Posts',
        description: 'Browse all posts from our WordPress blog',
        url: window.location.href,
      });
    }
  }, []);

  useEffect(() => {
    fetchPosts(page);
  }, [page]);

  const fetchPosts = async (currentPage: number) => {
    setLoading(true);
    setError(null);

    try {
      const response = await fetch(
        `/api/wordpress/posts?per_page=${perPage}&page=${currentPage}`
      );

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data = await response.json();
      // Normalize posts data format and ensure unique IDs
      const postsArray = data.posts || (Array.isArray(data) ? data : []);
      const fetchedPosts = postsArray
        .map((post: any, index: number) => ({
          ...post,
          id: post.id || post.ID || index + 1, // Ensure id is never 0 or undefined
          title: post.title?.rendered || post.title || 'Untitled',
          content: post.content?.rendered || post.content || '',
          excerpt: post.excerpt?.rendered || post.excerpt || '',
          date: post.date || post.Date || new Date().toISOString(),
          link: post.link || post.Link || '',
          modified: post.modified || post.Modified || post.date || post.Date || new Date().toISOString(),
          author: post.author || post.Author || 0,
          categories: post.categories || post.Categories || [],
          tags: post.tags || post.Tags || [],
        }))
        .filter((post: any) => post.id > 0); // Filter out invalid posts
      setPosts(fetchedPosts);
      
      // Calculate total pages from response
      // If we got fewer posts than perPage, we're on the last page
      const total = data.count || fetchedPosts.length;
      setTotalPosts(total);
      
      // If we got full page, there might be more pages
      // Otherwise, this is the last page
      if (fetchedPosts.length < perPage) {
        setTotalPages(page);
      } else {
        // Estimate: assume there might be more pages
        // We'll show pagination if we have a full page
        setTotalPages(page + 1);
      }
      
      setLoading(false);
    } catch (err) {
      console.error('Failed to fetch WordPress posts:', err);
      setError(err instanceof Error ? err.message : 'Failed to load posts');
      setLoading(false);
    }
  };

  const handlePageChange = (newPage: number) => {
    if (newPage >= 1 && newPage <= totalPages) {
      setPage(newPage);
      if (typeof window !== 'undefined') {
        window.scrollTo({ top: 0, behavior: 'smooth' });
      }
    }
  };

  return (
    <ErrorBoundary>
      <div className="app">
        <Header />
        <main className="main">
          <section className="posts-page">
            <div className="container">
              <div className="posts-page-header">
                <h1>All Posts</h1>
                {!loading && totalPosts > 0 && (
                  <p className="posts-count">
                    Showing {posts.length} of {totalPosts} posts
                  </p>
                )}
              </div>

              {loading ? (
                <LoadingSkeleton />
              ) : error ? (
                <div className="error-message">
                  <p>{error}</p>
                  <button 
                    onClick={() => fetchPosts(page)}
                    className="retry-button"
                  >
                    Try Again
                  </button>
                </div>
              ) : posts.length > 0 ? (
                <>
                  <div className="posts-grid">
                    {posts.map((post, idx) => (
                      <div key={`post-${post.id}-${idx}`} style={{ animationDelay: `${idx * 0.05}s` }}>
                        <PostCard post={post} />
                      </div>
                    ))}
                  </div>

                  {(totalPages > 1 || page > 1) && (
                    <div className="pagination">
                      <button
                        onClick={() => handlePageChange(page - 1)}
                        disabled={page === 1}
                        className="pagination-button"
                        aria-label="Previous page"
                      >
                        ← Previous
                      </button>
                      
                      <div className="pagination-info">
                        <span>Page {page}{totalPages > page ? ` of ${totalPages}+` : ''}</span>
                      </div>
                      
                      <button
                        onClick={() => handlePageChange(page + 1)}
                        disabled={posts.length < perPage}
                        className="pagination-button"
                        aria-label="Next page"
                      >
                        Next →
                      </button>
                    </div>
                  )}
                </>
              ) : (
                <div className="no-posts">
                  <p>No posts available at the moment.</p>
                </div>
              )}
            </div>
          </section>
        </main>
        <Footer />
      </div>
    </ErrorBoundary>
  );
}
