import { useState, useEffect } from 'react';

function SimpleFetchText() {
  const [text, setText] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

//   useEffect(() => {
//     fetchText();
//   }, []);

  const fetchText = async () => {
    setLoading(true);
    setError(null);
    try {
      const response = await fetch('/web/message');
      if (!response.ok) {
        throw new Error('Failed to fetch text');
      }
      const textData = await response.text();
      setText(textData);
    } catch (err) {
      setError(err.message );
    } finally {
      setLoading(false);
    }
  };
  if (loading) return <div>Loading...</div>;
  if (error) return <div>Error: {error}</div>;

  return (
    <div>
      <button onClick={fetchText}>GetUrl</button>
      {loading && <div>Loading...</div>} 
      {error && <div>Error: {error}</div>}
      {text && <p>{text}</p>}
    </div>
  );
}

export default SimpleFetchText;