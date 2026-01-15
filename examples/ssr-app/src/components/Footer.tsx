import './Footer.css';

export default function Footer() {
  const currentYear = new Date().getFullYear();
  
  return (
    <footer className="footer">
      <div className="container">
        <div className="footer-content">
          <div className="footer-section">
            <h3>Fluxor SSR</h3>
            <p>Enterprise Event-Driven Runtime Engine for Go</p>
          </div>
          <div className="footer-section">
            <h4>Built With</h4>
            <ul>
              <li>React + TypeScript</li>
              <li>Go + Fluxor</li>
              <li>WordPress REST API</li>
            </ul>
          </div>
          <div className="footer-section">
            <h4>Features</h4>
            <ul>
              <li>Server-Side Rendering</li>
              <li>High Performance</li>
              <li>SEO Optimized</li>
            </ul>
          </div>
        </div>
        <div className="footer-bottom">
          <p>&copy; {currentYear} Fluxor SSR App. All rights reserved.</p>
        </div>
      </div>
    </footer>
  );
}
