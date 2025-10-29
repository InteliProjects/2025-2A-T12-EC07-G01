import React from "react";
import { useNavigate } from "react-router-dom";
import IconButton from "../IconButton/IconButton";
import "./RecommendedActions.css";

export default function RecommendedActions({ actions }) {

  const navigate = useNavigate();

	const handleExpand = (area) => () => {
		navigate(`/${area}`);
  }
	return (
		<div className="recommended-actions">
			<div className="block-header">
				<h3>Ações recomendadas</h3>
				<IconButton
					ariaLabel="Expandir ações recomendadas"
					onClick={handleExpand("recommendation")}
					className="card-action"
				>
					⤢
				</IconButton>
			</div>
			<p>Essas três ações têm maior prioridade em relação à observação:</p>
			<ul>
				{actions.map((a, i) => (
					<li key={i} className={`alert alert-${a.type}`}>
						⚠ {a.text}
					</li>
				))}
			</ul>
		</div>
	);
}