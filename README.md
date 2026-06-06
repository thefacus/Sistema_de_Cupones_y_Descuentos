# Sistema_de_Cupones_y_Descuentos

Funcionalidad para Usuarios: Sistema de Cupones y Descuentos
Permitir al usuario aplicar un cupón de descuento al momento de realizar la compra de una entrada. El sistema deberá validar automáticamente si el cupón existe, si continúa vigente, si alcanzó su límite de usos o si es válido para el evento seleccionado. En caso de ser válido, se aplicará el descuento correspondiente sobre el precio final de la entrada antes de confirmar la compra.
Permisos: La funcionalidad SÍ requiere validación de permisos de token, ya que forma parte del proceso de compra de entradas.
Funcionalidad para Administradores: Gestión de Cupones Promocionales
Permitir a los administradores crear, editar y desactivar cupones promocionales asociados a eventos específicos o de uso general. Cada cupón podrá configurarse con atributos como código identificatorio, porcentaje o monto de descuento, fecha de vencimiento, límite máximo de usos y estado de activación.
Permisos: La funcionalidad SÍ requiere validación de permisos de token, ya que forma parte de la administración del sistema y configuración de eventos.
Vista: Sistema de Cupones y Descuentos
Para los usuarios, durante el flujo de compra se añadirá un campo de texto para ingresar el código promocional. Si el cupón es válido, la interfaz mostrará el descuento aplicado y actualizará el precio final de la compra en tiempo real. En caso contrario, se visualizará un mensaje de error indicando el motivo de la invalidación.
Para los administradores, se agregará una sección dentro del panel de gestión que permita visualizar, crear, modificar y desactivar cupones promocionales mediante formularios simples con todos los datos necesarios para su configuración.
