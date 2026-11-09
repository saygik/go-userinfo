/*
    ID заявки GLPI теперь хранится у каждого полномочия пользователя,
    а не на уровне связи «пользователь — система». Старую колонку
    UserSoftwares.glpi_ticket_id не удаляем: она оставлена для
    совместимости с внешними отчётами и процедурами.

    Перед выполнением сделайте резервную копию базы.
    Скрипт идемпотентен: повторный запуск не создаст дубликаты.
*/

SET XACT_ABORT ON;
GO

IF COL_LENGTH(N'dbo.UserSoftwaresPermissions', N'glpi_ticket_id') IS NULL
BEGIN
    ALTER TABLE dbo.UserSoftwaresPermissions
        ADD glpi_ticket_id NVARCHAR(50) NULL;
END
GO

/*
    Переносим существующее значение из старого поля в основное
    (первое по id) полномочие пользователя. Если новое поле уже
    заполнено, значение не перезаписываем.
*/
IF COL_LENGTH(N'dbo.UserSoftwares', N'glpi_ticket_id') IS NOT NULL
   AND COL_LENGTH(N'dbo.UserSoftwaresPermissions', N'glpi_ticket_id') IS NOT NULL
BEGIN
    UPDATE p
    SET p.glpi_ticket_id = u.glpi_ticket_id
    FROM dbo.UserSoftwaresPermissions p
    INNER JOIN dbo.UserSoftwares u ON u.id = p.id_user_software
    WHERE p.glpi_ticket_id IS NULL
      AND u.glpi_ticket_id IS NOT NULL
      AND LTRIM(RTRIM(u.glpi_ticket_id)) <> ''
      AND p.id = (
          SELECT MIN(p2.id)
          FROM dbo.UserSoftwaresPermissions p2
          WHERE p2.id_user_software = p.id_user_software
      );
END
GO
