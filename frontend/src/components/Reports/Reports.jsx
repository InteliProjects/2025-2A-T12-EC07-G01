import React from "react";
import { useNavigate } from "react-router-dom";
import "./Reports.css";
import IconButton from "../IconButton/IconButton";

export default function Reports({ reports }) {
	const navigate = useNavigate();
    
  const handleExpand = (area) => () => {
    navigate(`/${area}`);
  }

	return (
		<div className="reports">
			<div className="block-header">
				<h3>Relatórios</h3>
				<IconButton
					ariaLabel="Expandir relatórios"
					onClick={handleExpand("reports")}
					className="card-action"
				>
					⤢
				</IconButton>
			</div>
			<ul>
				{reports.map((r, i) => (
					<li key={i}>
						{r.name} <span className="date">{r.date}</span>
					</li>
				))}
			</ul>
		</div>
	);
}
