import { Link, Outlet, useNavigate } from "react-router-dom";
import "../styles/layout.css";

export default function Layout() {
  const navigate = useNavigate();
  const token = localStorage.getItem("token");
  const isAuth = !!token;

  const handleLogout = () => {
    localStorage.removeItem("token");
    navigate("/login");
  };

  return (
    <div className="layout">
      <nav className="nav">
        <div className="nav-links">
          <Link to="/">Поиск</Link>
          <Link to="/admin">Админка</Link>
        </div>

        {/* ОДНА КНОПКА В ОДНОМ МЕСТЕ */}
        {!isAuth ? (
          <Link to="/login" className="auth-btn login-btn">
            Вход
          </Link>
        ) : (
          <button className="auth-btn logout-btn" onClick={handleLogout}>
            Выход
          </button>
        )}
      </nav>

      <main className="content">
        <Outlet />
      </main>
    </div>
  );
}