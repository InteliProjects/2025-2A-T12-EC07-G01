import React from "react";
import "./MainCard.css";
import SearchBar from "../SearchBar/SearchBar";
import Filter from "../Filter/Filter";

const MainCard = ({ children, onSearch, onFilter }) => {
	return (
		<div className="main-card-container">
			<div className="main-card">
				<div className="main-card-header">
					<h1 className="main-card-title">Ações Recomendadas</h1>
					<button className="collapse-button">
						{/* ...existing button content... */}
					</button>
				</div>
				<div className="search-filter-container">
					<div className="search-wrapper">
						<SearchBar onSearch={onSearch} />
					</div>
					<Filter onFilterChange={onFilter} />
				</div>
				<div className="main-card-content">{children}</div>
			</div>
		</div>
	);
};

export default MainCard;
