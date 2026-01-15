import { useEffect } from 'react';
import Header from '../components/Header';
import Footer from '../components/Footer';
import { Code, Rocket, Shield, Zap, Database, Globe } from 'lucide-react';
import { updateMetaTags } from '../utils/seo';
import './AboutPage.css';

export default function AboutPage() {
  // Update SEO on client-side only (useEffect runs after render)
  useEffect(() => {
    if (typeof window !== 'undefined') {
      updateMetaTags({
        title: 'About - Fluxor SSR',
        description: 'Learn about Fluxor SSR - Enterprise Event-Driven Runtime Engine for Go with React Server-Side Rendering',
        url: window.location.href,
      });
    }
  }, []);
  
  // Component must be renderable on server (no client-only code in render)

  const techStack = [
    {
      icon: <Code className="w-6 h-6" />,
      name: 'Go',
      description: 'High-performance backend runtime',
    },
    {
      icon: <Rocket className="w-6 h-6" />,
      name: 'React + TypeScript',
      description: 'Modern frontend with SSR',
    },
    {
      icon: <Database className="w-6 h-6" />,
      name: 'WordPress REST API',
      description: 'Content management integration',
    },
    {
      icon: <Zap className="w-6 h-6" />,
      name: 'FastHTTP',
      description: 'Ultra-fast HTTP server',
    },
    {
      icon: <Shield className="w-6 h-6" />,
      name: 'EventBus',
      description: 'Reactive event-driven architecture',
    },
    {
      icon: <Globe className="w-6 h-6" />,
      name: 'SSR',
      description: 'Server-side rendering for SEO',
    },
  ];

  const features = [
    {
      title: '4-Layer Architecture',
      description: 'Clean separation: Transport → Application Service → Domain → Storage Adapter',
    },
    {
      title: 'Event-Driven',
      description: 'Reactive patterns with EventBus for scalable microservices',
    },
    {
      title: 'High Performance',
      description: '100k+ RPS capability with optimized caching and zero-copy operations',
    },
    {
      title: 'SEO Optimized',
      description: 'Server-side rendering ensures fast initial load and search engine visibility',
    },
  ];

  return (
    <div className="app">
      <Header />
      <main className="main">
          <section className="about-hero">
            <div className="container">
              <h1>About Fluxor SSR</h1>
              <p className="about-subtitle">
                Enterprise Event-Driven Runtime Engine for Go with React Server-Side Rendering
              </p>
            </div>
          </section>

          <section className="about-content">
            <div className="container">
              <div className="about-section">
                <h2>What is Fluxor?</h2>
                <p>
                  Fluxor is an Enterprise Event-Driven Runtime Engine for Go, inspired by Vert.x and OTP (Erlang).
                  It's designed for building high-performance, scalable microservices with reactive patterns.
                </p>
                <p>
                  This SSR application demonstrates Fluxor's capabilities by combining:
                </p>
                <ul>
                  <li>Go backend with Fluxor runtime (100k+ RPS)</li>
                  <li>React + TypeScript frontend with server-side rendering</li>
                  <li>WordPress REST API for content management</li>
                  <li>EventBus for reactive event-driven architecture</li>
                  <li>4-layer clean architecture for maintainability</li>
                </ul>
              </div>

              <div className="about-section">
                <h2>Architecture</h2>
                <p>
                  This application follows a clean 4-layer architecture:
                </p>
                <div className="architecture-layers">
                  <div className="layer">
                    <h3>1. Transport Layer</h3>
                    <p>HTTP Handlers - Parse requests, call services, return responses</p>
                  </div>
                  <div className="layer">
                    <h3>2. Application Service</h3>
                    <p>Query Service - Aggregate data, pagination, EventBus integration</p>
                  </div>
                  <div className="layer">
                    <h3>3. Domain Layer</h3>
                    <p>Business logic, entities, value objects, validation</p>
                  </div>
                  <div className="layer">
                    <h3>4. Storage Adapter</h3>
                    <p>Repository pattern - WordPress client, data transformation</p>
                  </div>
                </div>
              </div>

              <div className="about-section">
                <h2>Key Features</h2>
                <div className="features-grid">
                  {features.map((feature, idx) => (
                    <div key={idx} className="feature-item">
                      <h3>{feature.title}</h3>
                      <p>{feature.description}</p>
                    </div>
                  ))}
                </div>
              </div>

              <div className="about-section">
                <h2>Technology Stack</h2>
                <div className="tech-grid">
                  {techStack.map((tech, idx) => (
                    <div key={idx} className="tech-item">
                      <div className="tech-icon">{tech.icon}</div>
                      <h3>{tech.name}</h3>
                      <p>{tech.description}</p>
                    </div>
                  ))}
                </div>
              </div>

              <div className="about-section">
                <h2>Performance</h2>
                <div className="performance-stats">
                  <div className="stat">
                    <div className="stat-value">100k+</div>
                    <div className="stat-label">Requests/Second</div>
                  </div>
                  <div className="stat">
                    <div className="stat-value">&lt;10ms</div>
                    <div className="stat-label">SSR Response Time</div>
                  </div>
                  <div className="stat">
                    <div className="stat-value">5-10MB</div>
                    <div className="stat-label">Memory Footprint</div>
                  </div>
                  <div className="stat">
                    <div className="stat-value">99.9%</div>
                    <div className="stat-label">Cache Hit Rate</div>
                  </div>
                </div>
              </div>

              <div className="about-section">
                <h2>Event-Driven Architecture</h2>
                <p>
                  Fluxor uses an EventBus for reactive communication between components:
                </p>
                <ul>
                  <li><strong>post.query.started</strong> - Published when a query begins</li>
                  <li><strong>post.fetched</strong> - Published when posts are successfully fetched</li>
                  <li><strong>post.query.error</strong> - Published on errors</li>
                  <li><strong>post.query.completed</strong> - Published when query completes</li>
                </ul>
                <p>
                  These events enable metrics collection, logging, and analytics without tight coupling.
                </p>
              </div>
            </div>
          </section>
        </main>
      <Footer />
    </div>
  );
}
