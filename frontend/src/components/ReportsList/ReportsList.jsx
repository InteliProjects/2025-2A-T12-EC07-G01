import React from "react";
import { useNavigate } from "react-router-dom";
import "./ReportsList.css";

export default function ReportsList({ reports }) {
  const navigate = useNavigate();

  const handleExpand = (area) => {
    navigate(`/${area}`);
  };

  return (
    <div className="reports">
      <ul>
        {reports.map((r, i) => (
          <li
            key={i}
            onClick={() => handleExpand(r.name)}
            className="report-item"
          >
            <div className="report-left">
              <span className="report-name">{r.name}</span>
              <span className="report-machine">({r.machine})</span>
            </div>
            <span className="date">{r.date}</span>
          </li>
        ))}
      </ul>
    </div>
  );

}
