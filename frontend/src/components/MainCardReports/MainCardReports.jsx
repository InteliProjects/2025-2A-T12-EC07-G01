import React from "react";
import "./MainCardReports.css";
import SearchBar from "../SearchBar/SearchBar";

export default function MainCardReports({ children, onSearch, onFilter, machines = [] }) {

  return (
    <div className="main-card-container">
      <div className="main-card">
        <div className="main-card-header">
          <h1 className="main-card-title">Relatórios</h1>
        </div>

        <div className="search-filter-container">
          <div className="search-wrapper">
            <SearchBar onSearch={onSearch} />
          </div>

          <div className="filter-wrapper">
            <select onChange={(e) => onFilter(e.target.value)}>
              <option value="">Todas as máquinas</option>
              {machines.map((m, i) => (
                <option key={i} value={m}>{m}</option>
              ))}
            </select>
          </div>
        </div>

        <div className="main-card-content">{children}</div>
      </div>
    </div>
  );
}
