import { renderToString } from 'react-dom/server';
import App from './App';
import AboutPage from './pages/AboutPage';
import PostsPage from './pages/PostsPage';
import PostDetail from './PostDetail';

// Helper to fetch post data for SSR
async function fetchPostForSSR(postId: string): Promise<any> {
  try {
    // Use relative URL - SSR server and Go backend should be on same domain
    // In production, both run behind same proxy/load balancer
    // In development, use localhost:8050
    const apiUrl = process.env.API_URL || (process.env.NODE_ENV === 'production' 
      ? '' // Relative URL in production
      : 'http://localhost:8050'); // Absolute URL in development
    
    const apiEndpoint = apiUrl 
      ? `${apiUrl}/api/wordpress/posts/${postId}`
      : `/api/wordpress/posts/${postId}`;
    
    console.log(`[SSR] Fetching post from: ${apiEndpoint}`);
    const response = await fetch(apiEndpoint, {
      headers: {
        'Accept': 'application/json',
      },
    });
    
    if (!response.ok) {
      console.warn(`[SSR] Failed to fetch post ${postId}: ${response.status} ${response.statusText}`);
      return null;
    }
    const data = await response.json();
    console.log(`[SSR] Fetched post ${postId} for SSR:`, data.title || data.Title || 'No title');
    return data;
  } catch (error) {
    console.error(`[SSR] Error fetching post ${postId} for SSR:`, error);
    return null;
  }
}

export async function render(url: string) {
  try {
    console.log(`[SSR] Starting render for URL: ${url}`);
    
    // Extract pathname from URL (remove query string and hash)
    let location = url.split('?')[0].split('#')[0];
    
    // Ensure location starts with /
    if (!location.startsWith('/')) {
      location = '/' + location;
    }
    
    console.log(`[SSR] Rendering with location: "${location}" (from URL: "${url}")`);
    
    // Check if this is a post detail page
    const postDetailMatch = location.match(/^\/post\/(\d+)$/);
    if (postDetailMatch) {
      const postId = postDetailMatch[1];
      console.log(`[SSR] Detected post detail page for ID: ${postId}`);
      
      try {
        // Fetch post data for SSR
        const postData = await fetchPostForSSR(postId);
        
        const { StaticRouter } = await import('react-router-dom');
        
        // Render PostDetail with data (we'll need to pass data as prop or use context)
        // For now, just render the component - client-side will fetch if SSR data not available
        const html = renderToString(
          <StaticRouter location={location}>
            <PostDetail />
          </StaticRouter>
        );
        
        console.log(`[SSR] PostDetail render complete, HTML length: ${html.length}`);
        if (html.length > 0) {
          return html;
        }
      } catch (postError) {
        console.error(`[SSR] PostDetail render failed:`, postError);
      }
    }
    
    // Strategy 1: Try direct component render with StaticRouter context
    // Components may use Link/hooks that require router context
    let directHtml: string | null = null;
    try {
      const { StaticRouter } = await import('react-router-dom');
      
      if (location === '/about') {
        directHtml = renderToString(
          <StaticRouter location={location}>
            <AboutPage />
          </StaticRouter>
        );
        console.log(`[SSR] Direct AboutPage render length: ${directHtml.length}`);
      } else if (location === '/posts') {
        directHtml = renderToString(
          <StaticRouter location={location}>
            <PostsPage />
          </StaticRouter>
        );
        console.log(`[SSR] Direct PostsPage render length: ${directHtml.length}`);
      } else if (location === '/') {
        // HomePage is a function inside App.tsx, need to render App
        directHtml = renderToString(
          <StaticRouter location={location}>
            <App />
          </StaticRouter>
        );
        console.log(`[SSR] Direct App (HomePage) render length: ${directHtml.length}`);
      }
      
      // If direct render works, use it (bypasses Routes component issues)
      if (directHtml && directHtml.length > 0) {
        console.log(`[SSR] Using direct render for ${location}`);
        return directHtml;
      }
    } catch (directError) {
      console.error(`[SSR] Direct component render failed:`, directError);
    }
    
    // Strategy 2: Fallback to Routes component (if direct render fails)
    // This should rarely be needed now, but kept as fallback
    try {
      const { StaticRouter } = await import('react-router-dom');
      console.log(`[SSR] Fallback: Trying Routes component approach`);
      
      const html = renderToString(
        <StaticRouter location={location} basename="">
          <App />
        </StaticRouter>
      );
      
      console.log(`[SSR] Routes render complete, HTML length: ${html.length}`);
      if (html.length > 0) {
        return html;
      }
    } catch (routerError) {
      console.error(`[SSR] Routes render failed:`, routerError);
    }
    
    // Final fallback: Return loading state
    console.warn(`[SSR] All render strategies failed for ${location}, returning fallback`);
    return '<div class="app"><div class="container"><p>Loading...</p></div></div>';
    
  } catch (error) {
    console.error(`[SSR] Render error for URL ${url}:`, error);
    console.error(`[SSR] Error stack:`, error instanceof Error ? error.stack : String(error));
    return `<div class="app"><div class="container"><p>Error rendering page. Please refresh.</p></div></div>`;
  }
}
