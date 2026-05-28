import { useEffect, useState } from "react";
import "../styles/admin.css";
import { apiFetch } from "../services/apiFetch.js";

export default function Admin() {
  const [stats, setStats] = useState(null);
  const [loading, setLoading] = useState(true);

  const [message, setMessage] = useState("");
  const [visible, setVisible] = useState(false);

  const [updating, setUpdating] = useState(false);

  const fetchStats = async () => {
    try {
      setLoading(true);
      const res = await fetch("http://localhost:28080/api/db/stats");
      const data = await res.json();
      setStats(data);
    } catch {
      showMessage("Ошибка загрузки статистики");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchStats();
  }, []);

  const showMessage = (text) => {
    setVisible(false);

    requestAnimationFrame(() => {
      setMessage(text);

      requestAnimationFrame(() => {
        setVisible(true);
      });
    });
  };

  const handleUpdate = async () => {
    setUpdating(true);

    try {
      const res = await apiFetch("http://localhost:28080/api/db/update", {
        method: "POST",
      });

      if (!res) return;

      if (res.status === 202) {
        showMessage("База данных уже обновляется");
        return;
      }

      if (!res.ok) {
        throw new Error();
      }

      await fetchStats();
      showMessage("Обновление базы данных завершено");
    } catch {
      showMessage("Ошибка при обновлении");
    } finally {
      setUpdating(false);
    }
  };

  const handleDelete = async () => {
    try {
      const res = await apiFetch("http://localhost:28080/api/db", {
        method: "DELETE",
      });

      if (!res) return;

      if (!res.ok) {
        throw new Error();
      }

      await fetchStats();
      showMessage("База данных очищена");
    } catch {
      showMessage("Ошибка при удалении");
    }
  };


  return (
    <div className="admin-container">
      <h1>Админ-панель</h1>

      <div className={`message ${visible ? "visible" : "hidden"}`}>
        {message}
      </div>

      {stats && (
        <div className="stats-grid">
          <div className="card">
            <h3>Всего слов</h3>
            <p>{stats.words_total}</p>
          </div>

          <div className="card">
            <h3>Уникальные слова</h3>
            <p>{stats.words_unique}</p>
          </div>

          <div className="card">
            <h3>Загружено комиксов</h3>
            <p>{stats.comics_fetched}</p>
          </div>

          <div className="card">
            <h3>Всего комиксов</h3>
            <p>{stats.comics_total}</p>
          </div>
        </div>
      )}

      <div className="actions">
        <button
          className="update-btn"
          onClick={handleUpdate}
          disabled={updating}
        >
          {updating ? (
            <span className="btn-loading">
              <span className="spinner"></span>
              Обновляется...
            </span>
          ) : (
            "Обновить БД"
          )}
        </button>

        <button
          className="delete-btn"
          onClick={handleDelete}
          disabled={updating}
        >
          Очистить БД
        </button>
      </div>
    </div>
  );
}