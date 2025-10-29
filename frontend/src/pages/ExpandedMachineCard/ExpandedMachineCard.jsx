import React from "react";
import { LineChart, Line, XAxis, YAxis, ResponsiveContainer } from "recharts";
import { useNavigate } from "react-router-dom";
import "./ExpandedMachineCard.css";
import Header from "../../components/Header/Header";

const ExpandedMachineCard = ({ machineNumber = 1 }) => {
    const navigate = useNavigate();

    const mockData = [
        { month: "Jan", value: 26.2 },
        { month: "Fev", value: 26.8 },
        { month: "Mar", value: 26.6 },
        { month: "Abr", value: 27.8 },
        { month: "Mai", value: 26.4 },
        { month: "Jun", value: 26.0 },
        { month: "Jul", value: 26.8 },
        { month: "Ago", value: 27.1 },
        { month: "Set", value: 26.2 },
        { month: "Out", value: 26.4 },
        { month: "Nov", value: 26.8 },
        { month: "Dez", value: 26.5 },
    ];

    const machineInfo = [
        { label: "Tempo para falha", value: "72h" },
        { label: "RPM", value: "1.450" },
        { label: "Pressão de Saída", value: "2.3 bar" },
        { label: "Pressão de Entrada", value: "2.0 bar" },
    ];

    const recommendation =
        "Lorem ipsum dolor sit amet. Quo nesciunt accusamus qui enim repellat quo iure Lorem ipsum dolor sit amet.  Isum dolor sit amet. Quo nesciunt accusamus qui enim repellat quo iure Lorem ipsum dolor sit amet.orem ipsum dolor sit amet. Quo nesciunt accusamus qui enim repellat quo iure Lorem ipsum dolor sit amet.  Isum dolor sit amet. Quo nesciunt accusamus qui enim repellat quo iure Lorem ipsum dolor sit amet.";

    return (
        <>
            <Header />
            <div className="expanded-machine-container">
                <div className="expanded-machine-card">
                    <div className="expanded-machine-header">
                        <h2 className="expanded-machine-title">Máquina {machineNumber}</h2>
                        <button 
                            className="expanded-close-button"
                            onClick={() => navigate('/recommendation')}
                        >
                            <svg width="32" height="32" viewBox="0 0 24 24" fill="none">
                                <path
                                    d="M18 6L6 18M6 6L18 18"
                                    stroke="currentColor"
                                    strokeWidth="2"
                                    strokeLinecap="round"
                                    strokeLinejoin="round"
                                />
                            </svg>
                        </button>
                    </div>

                    {/* Wrapper para centralizar verticalmente */}
                    <div className="expanded-card-content-wrapper">
                        <div className="expanded-card-content">
                            <div className="expanded-chart-section">
                                <h3 className="expanded-chart-title">Gráfico de Histórico de Performance</h3>
                                <div className="expanded-chart-container">
                                    <ResponsiveContainer width="90%" height={280}>
                                        <LineChart data={mockData}>
                                            <XAxis
                                                dataKey="month"
                                                axisLine={false}
                                                tickLine={false}
                                                tick={{ fontSize: 12, fill: "#666" }}
                                            />
                                            <YAxis
                                                domain={["dataMin - 0.5", "dataMax + 0.5"]}
                                                axisLine={false}
                                                tickLine={false}
                                                tick={{ fontSize: 12, fill: "#666" }}
                                                width={30}
                                            />
                                            <Line
                                                type="monotone"
                                                dataKey="value"
                                                stroke="#1e40af"
                                                strokeWidth={4}
                                                dot={{ fill: "#1e40af", strokeWidth: 3, r: 8 }}
                                                activeDot={{ r: 12, strokeWidth: 0 }}
                                            />
                                        </LineChart>
                                    </ResponsiveContainer>
                                </div>
                            </div>

                            <div className="expanded-info-section">
                                {machineInfo.map((info, index) => (
                                    <div key={index} className="expanded-info-item">
                                        <span className="expanded-info-label">{info.label}</span>
                                        <span className="expanded-info-value">{info.value}</span>
                                    </div>
                                ))}
                            </div>
                        </div>
                    </div>

                    {/* Recomendação fixa no final do card */}
                    <div className="expanded-recommendation-section">
                        <h4 className="expanded-recommendation-title">Recomendação:</h4>
                        <p className="expanded-recommendation-text">{recommendation}</p>
                    </div>
                </div>
            </div>
        </>
    );
};

export default ExpandedMachineCard;
