import { Link } from 'react-router-dom';
import { Home } from 'lucide-react';
import './Header.css';

export default function Header() {
  return (
    <header className="header">
      <div className="container">
        <div className="logo">
          <Home className="w-6 h-6" />
          <Link to="/">
            <h1>Fluxor SSR</h1>
          </Link>
        </div>
        <nav>
          <Link to="/">Home</Link>
          <Link to="/posts">Posts</Link>
          <Link to="/about">About</Link>
        </nav>
      </div>
    </header>
  );
}
