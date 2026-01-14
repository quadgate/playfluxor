import { Link } from 'react-router-dom';
import { Calendar, ArrowRight } from 'lucide-react';
import './PostCard.css';

interface Post {
  id: number;
  title: string;
  content: string;
  excerpt: string;
  date: string;
}

interface PostCardProps {
  post: Post;
}

export default function PostCard({ post }: PostCardProps) {
  const formattedDate = new Date(post.date).toLocaleDateString('en-US', {
    year: 'numeric',
    month: 'long',
    day: 'numeric'
  });

  return (
    <article className="post-card">
      <div className="post-card-content">
        <h3>
          <Link 
            to={`/post/${post.id}`}
            dangerouslySetInnerHTML={{ __html: post.title }} 
          />
        </h3>
        <p className="post-meta">
          <Calendar className="icon" />
          <span>{formattedDate}</span>
        </p>
        <div 
          className="post-excerpt" 
          dangerouslySetInnerHTML={{ 
            __html: post.excerpt || post.content.substring(0, 200) + '...' 
          }} 
        />
        <Link 
          to={`/post/${post.id}`}
          className="read-more"
        >
          Read more
          <ArrowRight className="icon" />
        </Link>
      </div>
    </article>
  );
}
