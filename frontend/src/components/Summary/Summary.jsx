import React from "react";
import "./Summary.css";

export default function Summary({ items }) {
	return (
		<div className="summary">
			{items.map((item, i) => (
				<div key={i} className="summary-card">
					<h2>{item.value}</h2>
					<p>{item.label}</p>
				</div>
			))}
		</div>
	);
}
