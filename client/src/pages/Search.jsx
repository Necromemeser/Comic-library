import { useState } from "react";
import "../styles/search.css";
import notFoundImg from "../assets/not-found.png";

export default function Search() {
  const [query, setQuery] = useState("");
  const [results, setResults] = useState([]);
  const [index, setIndex] = useState(0);
  const [direction, setDirection] = useState("right");
  const [animating, setAnimating] = useState(false);
  const [hasSearched, setHasSearched] = useState(false);

  const handleSearch = async () => {
    try {
      const res = await fetch(
        `http://localhost:28080/api/isearch?phrase=${query}&limit=25`
      );
      const data = await res.json();

      setResults(data.comics || []);
      setIndex(0);
      setHasSearched(true);
    } catch (err) {
      console.error("Search error:", err);
    }
  };

  const changeSlide = (newIndex, dir) => {
    if (animating || newIndex < 0 || newIndex >= results.length) return;

    setDirection(dir);
    setAnimating(true);

    setTimeout(() => {
      setIndex(newIndex);
      setAnimating(false);
    }, 200);
  };

  const prev = () => changeSlide(index - 1, "left");
  const next = () => changeSlide(index + 1, "right");

  const current = results[index];

  return (
    <div className="search-container">
      <h1>Поиск комиксов</h1>

      <input
        className="search-input"
        type="text"
        placeholder="Введите название..."
        value={query}
        onChange={(e) => setQuery(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Enter" && query.trim()) {
            handleSearch();
          }
        }}
      />

      <button
        className="search-button"
        onClick={handleSearch}
        disabled={!query.trim()}
      >
        Найти
      </button>

      {hasSearched && results.length === 0 && (
        <div className="no-results">
          <p>По вашему запросу ничего не найдено 😔</p>
          <img src={notFoundImg} alt="Ничего не найдено" className="no-results-image" />
        </div>
      )}

      {results.length > 0 && (
        <div className="carousel">
          <div className="image-frame">
            <img
              key={current.ID}
              src={current.URL}
              alt=""
              className={`carousel-image ${
                animating
                  ? direction === "right"
                    ? "exit-left"
                    : "exit-right"
                  : "active"
              }`}
            />
          </div>

          <div className="counter">
            {index + 1} / {results.length}
          </div>

          <div className="controls">
            <button onClick={prev} disabled={index === 0}>
              ⬅
            </button>

            <button
              onClick={next}
              disabled={index === results.length - 1}
            >
              ➡
            </button>
          </div>
        </div>
      )}
    </div>
  );
}