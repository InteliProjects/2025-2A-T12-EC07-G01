import React, { useState, useRef, useEffect } from "react";
import { Link } from "react-router-dom";
import "./Header.css";
import logo from "../../assets/logo.svg";
import notification from "../../assets/notification.svg";
import user from "../../assets/user.svg";

const notifications = [
  {
    id: 1,
    title: "Atertia de falha ITU-400",
    text: "Lorem Ipsum is simply dummy text of the printing and typesetting industry.",
    date: "23-09-2025 14:30",
    read: false
  },
  {
    id: 2,
    title: "Atertia de falha ITU-301",
    text: "Lorem Ipsum is simply dummy text of the printing and typesetting industry,Lorem Ipsum is simply dummy text of the printing and typesetting industry",
    date: "22-09-2025 09:15",
    read: false
  },
  {
    id: 3,
    title: "ERROR 418 ",
    text: "I'm a teapot: Sou um bule de chá",
    date: "21-09-2025 16:45",
    read: true
  },
  {
    id: 4,
    title: "Relatorio Baixado",
    text: "Lorem Ipsum is simply dummy text of the printing and typesetting industry",
    date: "20-09-2025 08:00",
    read: false
  }
];

export default function Header() {
  const [isNotificationOpen, setIsNotificationOpen] = useState(false);
  const [notificationList, setNotificationList] = useState(notifications);
  const notificationRef = useRef(null);

  // Conta notificações não lidas
  const unreadCount = notificationList.filter(n => !n.read).length;

  // Fecha o popup quando clica fora
  useEffect(() => {
    function handleClickOutside(event) {
      if (notificationRef.current && !notificationRef.current.contains(event.target)) {
        setIsNotificationOpen(false);
      }
    }

    if (isNotificationOpen) {
      document.addEventListener('mousedown', handleClickOutside);
    }

    return () => {
      document.removeEventListener('mousedown', handleClickOutside);
    };
  }, [isNotificationOpen]);

  const toggleNotifications = () => {
    console.log("Clicou no sino - Estado atual:", isNotificationOpen);
    setIsNotificationOpen(!isNotificationOpen);
  };

  const markAllAsRead = () => {
    // Marca todas as notificações como lidas
    setNotificationList(notificationList.map(n => ({ ...n, read: true })));
    console.log("Marcando todas as notificações como lidas...");
    // Aqui você implementaria a lógica para marcar todas como lidas na API
  };

  const markAsRead = (notificationId) => {
    // Marca uma notificação específica como lida
    setNotificationList(notificationList.map(n => 
      n.id === notificationId ? { ...n, read: true } : n
    ));
  };

  return (
    <header className="header">
      <div className="header-left">
        <Link to ="/home">
          <img src={logo} alt="Itucanos" className="logo" />
        </Link>
      </div>
      <div className="header-icons">
        <div className="notification-container" ref={notificationRef}>
          <span className="icon notification-icon" onClick={toggleNotifications}>
            <img src={notification} alt="Notification" />
            {unreadCount > 0 && (
              <span className="notification-badge">{unreadCount}</span>
            )}
          </span>
          
          {isNotificationOpen && (
            <>
              <div className="notification-overlay"></div>
              <div className="notification-popup">
                <div className="notification-header">
                  <h3>Notificações</h3>
                  <button className="mark-all-read" onClick={markAllAsRead}>
                    Marcar tudo como lido
                  </button>
                </div>
                
                <div className="notification-list">
                  {notificationList.map((notification) => (
                    <div 
                      key={notification.id} 
                      className={`notification-item ${!notification.read ? 'unread' : ''}`}
                      onClick={() => markAsRead(notification.id)}
                    >
                      <div className="notification-content">
                        <div className="notification-header-item">
                          <h4 className="notification-title">{notification.title}</h4>
                          {!notification.read && <div className="unread-dot"></div>}
                        </div>
                        <p className="notification-text">{notification.text}</p>
                        <span className="notification-date">{notification.date}</span>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            </>
          )}
        </div>
        
        <span className="icon">
          <img src={user} alt="User" />
        </span>
      </div>
    </header>
  );
}