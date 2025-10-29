import React, { useState } from "react";
import "./Filter.css";

const Filter = ({ onFilterChange, initialSelected = [] }) => {
	const [selectedFilters, setSelectedFilters] = useState(initialSelected);

	const filterOptions = [
		{ id: "critical", label: "Crítico", color: "red" },
		{ id: "high", label: "Alto", color: "red" },
		{ id: "medium", label: "Médio", color: "orange" },
		{ id: "low", label: "Baixo", color: "yellow" },
	];

	const toggleFilter = (filterId) => {
		let newSelected;

		if (selectedFilters.includes(filterId)) {
			newSelected = selectedFilters.filter((id) => id !== filterId);
		} else {
			newSelected = [...selectedFilters, filterId];
		}

		setSelectedFilters(newSelected);

		if (onFilterChange) {
			onFilterChange(newSelected);
		}
	};

	const clearFilters = () => {
		setSelectedFilters([]);
		if (onFilterChange) {
			onFilterChange([]);
		}
	};

	return (
		<div className="priority-filter">
			<span className="filter-label">Prioridade</span>
			<div className="filter-buttons">
				{filterOptions.map((option) => (
					<button
						key={option.id}
						className={`filter-button filter-${option.color} ${
							selectedFilters.includes(option.id) ? "selected" : ""
						}`}
						onClick={() => toggleFilter(option.id)}
					>
						{option.label}
					</button>
				))}
				<button className="filter-button filter-clear" onClick={clearFilters}>
					Limpar
				</button>
			</div>
		</div>
	);
};

export default Filter;
