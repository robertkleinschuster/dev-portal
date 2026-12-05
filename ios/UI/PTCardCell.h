// PTCardCell - a notice in a list: a symbol, a title, a text and up to two buttons (the first prominent).
// Used for the Portal's own update, its profile running out, the offer of notifications and the progress
// of "Alle aktualisieren".
#import <UIKit/UIKit.h>

NS_ASSUME_NONNULL_BEGIN

@interface PTCardCell : UITableViewCell
- (void)showSymbol:(NSString *)symbol tint:(UIColor *)tint title:(NSString *)title text:(nullable NSString *)text
           primary:(nullable NSString *)primary secondary:(nullable NSString *)secondary;
@property (nonatomic, copy, nullable) void (^onPrimary)(void);
@property (nonatomic, copy, nullable) void (^onSecondary)(void);
@end

NS_ASSUME_NONNULL_END
