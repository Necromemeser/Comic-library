import { useState } from "react";
import { useNavigate } from "react-router-dom";
import "../styles/login.css";

export default function Login() {
  const [name, setName] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");

  const navigate = useNavigate();

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError("");

    try {
      const res = await fetch("http://localhost:28080/api/login", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          name,
          password,
        }),
      });

      if (!res.ok) {
        throw new Error("Неверный логин или пароль");
      }

      const token = await res.text();

      localStorage.setItem("token", token);

      navigate("/admin");
    } catch (err) {
      setError(err.message || "Ошибка при входе");
    }
  };

  return (
    <div className="login-container">
      <h1>Вход в систему</h1>

      <form className="login-form" onSubmit={handleSubmit}>
        <input
          type="text"
          placeholder="Логин"
          value={name}
          onChange={(e) => setName(e.target.value)}
          required
        />

        <input
          type="password"
          placeholder="Пароль"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          required
        />

        <button type="submit" disabled={!name.trim() || !password.trim()}>
          Войти
        </button>
      </form>

      {error && <p className="error">{error}</p>}
    </div>
  );
}