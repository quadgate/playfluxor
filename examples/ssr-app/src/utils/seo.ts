export interface SEOData {
  title?: string;
  description?: string;
  image?: string;
  url?: string;
  type?: string;
}

export function updateMetaTags(data: SEOData) {
  // Only run on client-side
  if (typeof window === 'undefined' || typeof document === 'undefined') {
    return;
  }

  const { title, description, image, url, type = 'website' } = data;

  // Update title
  if (title) {
    document.title = `${title} | Fluxor SSR`;
  }

  // Update or create meta tags
  const updateMetaTag = (name: string, content: string, attribute: string = 'name') => {
    let tag = document.querySelector(`meta[${attribute}="${name}"]`);
    if (!tag) {
      tag = document.createElement('meta');
      tag.setAttribute(attribute, name);
      document.head.appendChild(tag);
    }
    tag.setAttribute('content', content);
  };

  // Basic meta tags
  if (description) {
    updateMetaTag('description', description);
  }

  // Open Graph tags
  if (title) updateMetaTag('og:title', title, 'property');
  if (description) updateMetaTag('og:description', description, 'property');
  if (image) updateMetaTag('og:image', image, 'property');
  if (url) updateMetaTag('og:url', url, 'property');
  updateMetaTag('og:type', type, 'property');

  // Twitter Card tags
  if (title) updateMetaTag('twitter:title', title);
  if (description) updateMetaTag('twitter:description', description);
  if (image) updateMetaTag('twitter:image', image);
  updateMetaTag('twitter:card', 'summary_large_image');
}
